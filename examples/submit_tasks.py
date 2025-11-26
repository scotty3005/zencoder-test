#!/usr/bin/env python3
"""
Example script demonstrating concurrent task submissions to the Task API.

This script submits 10 tasks requesting Python functions that print "Hello World"
in different languages, then polls for their completion status.
"""

import argparse
import asyncio
import logging
import sys
import time
from dataclasses import dataclass
from typing import Optional

import aiohttp

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(levelname)s - %(name)s - %(message)s",
    datefmt="%Y-%m-%d %H:%M:%S",
)
logger = logging.getLogger(__name__)


@dataclass
class TaskDefinition:
    """Represents a task to be submitted to the API."""

    language: str
    greeting: str

    @property
    def name(self) -> str:
        return f"Hello World in {self.language}"

    @property
    def description(self) -> str:
        return (
            f"Write a Python function that prints '{self.greeting}' "
            f"(Hello World in {self.language}) to standard output."
            f"Put the code into a file named 'greetings.py'"
        )


# Define 10 languages with their Hello World translations
TASKS = [
    TaskDefinition("English", "Hello World"),
    TaskDefinition("Spanish", "Hola Mundo"),
    TaskDefinition("Italian", "Ciao Mondo"),
    TaskDefinition("French", "Bonjour le Monde"),
    TaskDefinition("German", "Hallo Welt"),
    TaskDefinition("Portuguese", "Olá Mundo"),
    TaskDefinition("Japanese", "こんにちは世界"),
    TaskDefinition("Chinese", "你好世界"),
    TaskDefinition("Russian", "Привет мир"),
    TaskDefinition("Arabic", "مرحبا بالعالم"),
]

# Constants
DEFAULT_API_BASE_URL = "http://localhost:8080"
REPORTER_EMAIL = "example.user@company.domain"
POLL_INTERVAL_SECONDS = 3
TIMEOUT_MINUTES = 10
DONE_STATUS = "DONE"


async def create_task(
    session: aiohttp.ClientSession,
    base_url: str,
    task_def: TaskDefinition,
) -> Optional[str]:
    """
    Submit a single task to the API.

    Args:
        session: The aiohttp client session.
        base_url: The base URL of the API.
        task_def: The task definition to submit.

    Returns:
        The task ID if successful, None otherwise.
    """
    url = f"{base_url}/create-task"
    payload = {
        "reporter": REPORTER_EMAIL,
        "name": task_def.name,
        "description": task_def.description,
    }

    logger.info(
        "Submitting task: %s",
        task_def.name,
    )
    logger.debug("Request payload: %s", payload)

    try:
        async with session.post(url, json=payload) as response:
            if response.status == 201:
                data = await response.json()
                task_id = data.get("task_id")
                logger.info(
                    "Task '%s' created successfully with ID: %s",
                    task_def.name,
                    task_id,
                )
                return task_id
            else:
                error_text = await response.text()
                logger.error(
                    "Failed to create task '%s'. Status: %d, Response: %s",
                    task_def.name,
                    response.status,
                    error_text,
                )
                return None
    except aiohttp.ClientError as e:
        logger.exception(
            "Network error while creating task '%s': %s",
            task_def.name,
            e,
        )
        return None


async def get_task_status(
    session: aiohttp.ClientSession,
    base_url: str,
    task_id: str,
) -> Optional[str]:
    """
    Get the status of a task from the API.

    Args:
        session: The aiohttp client session.
        base_url: The base URL of the API.
        task_id: The ID of the task to check.

    Returns:
        The task status if successful, None otherwise.
    """
    url = f"{base_url}/get-task/{task_id}"

    logger.debug("Checking status for task ID: %s", task_id)

    try:
        async with session.get(url) as response:
            if response.status == 200:
                data = await response.json()
                status = data.get("status")
                logger.debug(
                    "Task %s status: %s",
                    task_id,
                    status,
                )
                return status
            else:
                error_text = await response.text()
                logger.error(
                    "Failed to get status for task %s. Status: %d, Response: %s",
                    task_id,
                    response.status,
                    error_text,
                )
                return None
    except aiohttp.ClientError as e:
        logger.exception(
            "Network error while getting status for task %s: %s",
            task_id,
            e,
        )
        return None


async def submit_all_tasks(
    session: aiohttp.ClientSession,
    base_url: str,
) -> dict[str, TaskDefinition]:
    """
    Submit all tasks concurrently.

    Args:
        session: The aiohttp client session.
        base_url: The base URL of the API.

    Returns:
        A dictionary mapping task IDs to their definitions.
    """
    logger.info("Starting concurrent submission of %d tasks", len(TASKS))

    # Create all tasks concurrently
    tasks = [create_task(session, base_url, task_def) for task_def in TASKS]
    results = await asyncio.gather(*tasks)

    # Map task IDs to their definitions
    task_map: dict[str, TaskDefinition] = {}
    for task_def, task_id in zip(TASKS, results):
        if task_id is not None:
            task_map[task_id] = task_def
        else:
            logger.warning(
                "Task '%s' was not created successfully",
                task_def.name,
            )

    logger.info(
        "Successfully submitted %d out of %d tasks",
        len(task_map),
        len(TASKS),
    )

    return task_map


async def poll_task_statuses(
    session: aiohttp.ClientSession,
    base_url: str,
    task_map: dict[str, TaskDefinition],
    timeout_seconds: float,
    poll_interval: float,
) -> bool:
    """
    Poll task statuses until all are DONE or timeout is reached.

    Args:
        session: The aiohttp client session.
        base_url: The base URL of the API.
        task_map: A dictionary mapping task IDs to their definitions.
        timeout_seconds: Maximum time to wait in seconds.
        poll_interval: Time between polls in seconds.

    Returns:
        True if all tasks completed successfully, False otherwise.
    """
    start_time = time.time()
    pending_tasks = set(task_map.keys())
    completed_tasks: set[str] = set()
    poll_count = 0

    logger.info(
        "Starting to poll %d tasks. Timeout: %d seconds, Poll interval: %d seconds",
        len(pending_tasks),
        timeout_seconds,
        poll_interval,
    )

    while pending_tasks:
        poll_count += 1
        elapsed = time.time() - start_time

        # Check for timeout
        if elapsed >= timeout_seconds:
            logger.error(
                "Timeout reached after %.1f seconds. %d tasks still pending: %s",
                elapsed,
                len(pending_tasks),
                list(pending_tasks),
            )
            for task_id in pending_tasks:
                task_def = task_map[task_id]
                logger.error(
                    "  - Task '%s' (ID: %s) did not complete",
                    task_def.name,
                    task_id,
                )
            return False

        logger.info(
            "Poll #%d - Elapsed: %.1f seconds - Pending: %d, Completed: %d",
            poll_count,
            elapsed,
            len(pending_tasks),
            len(completed_tasks),
        )

        # Check status of all pending tasks concurrently
        status_tasks = [
            get_task_status(session, base_url, task_id) for task_id in pending_tasks
        ]
        statuses = await asyncio.gather(*status_tasks)

        # Process results
        newly_completed = []
        for task_id, status in zip(list(pending_tasks), statuses):
            task_def = task_map[task_id]
            if status == DONE_STATUS:
                logger.info(
                    "Task '%s' (ID: %s) completed with status: %s",
                    task_def.name,
                    task_id,
                    status,
                )
                newly_completed.append(task_id)
            elif status is None:
                logger.warning(
                    "Could not retrieve status for task '%s' (ID: %s)",
                    task_def.name,
                    task_id,
                )
            else:
                logger.debug(
                    "Task '%s' (ID: %s) current status: %s",
                    task_def.name,
                    task_id,
                    status,
                )

        # Update sets
        for task_id in newly_completed:
            pending_tasks.remove(task_id)
            completed_tasks.add(task_id)

        if newly_completed:
            logger.info(
                "%d tasks completed in this poll cycle. Remaining: %d",
                len(newly_completed),
                len(pending_tasks),
            )

        # Wait before next poll if there are still pending tasks
        if pending_tasks:
            logger.debug("Waiting %d seconds before next poll", poll_interval)
            await asyncio.sleep(poll_interval)

    total_time = time.time() - start_time
    logger.info(
        "All %d tasks completed successfully in %.1f seconds after %d polls",
        len(completed_tasks),
        total_time,
        poll_count,
    )

    return True


async def main(base_url: str) -> int:
    """
    Main entry point for the script.

    Args:
        base_url: The base URL of the API.

    Returns:
        Exit code (0 for success, 1 for failure).
    """
    logger.info("=" * 60)
    logger.info("Task Submission Example Script")
    logger.info("=" * 60)
    logger.info("API Base URL: %s", base_url)
    logger.info("Number of tasks to submit: %d", len(TASKS))
    logger.info("Poll interval: %d seconds", POLL_INTERVAL_SECONDS)
    logger.info("Timeout: %d minutes", TIMEOUT_MINUTES)
    logger.info("=" * 60)

    timeout_seconds = TIMEOUT_MINUTES * 60

    async with aiohttp.ClientSession() as session:
        # Submit all tasks concurrently
        task_map = await submit_all_tasks(session, base_url)

        if not task_map:
            logger.error("No tasks were created successfully. Exiting.")
            return 1

        if len(task_map) < len(TASKS):
            logger.warning(
                "Only %d out of %d tasks were created. Continuing with available tasks.",
                len(task_map),
                len(TASKS),
            )

        # Poll for completion
        success = await poll_task_statuses(
            session,
            base_url,
            task_map,
            timeout_seconds,
            POLL_INTERVAL_SECONDS,
        )

        if success:
            logger.info("=" * 60)
            logger.info("SUCCESS: All tasks completed!")
            logger.info("=" * 60)
            return 0
        else:
            logger.error("=" * 60)
            logger.error("FAILURE: Not all tasks completed within the timeout period.")
            logger.error("=" * 60)
            return 1


def parse_arguments() -> argparse.Namespace:
    """Parse command line arguments."""
    parser = argparse.ArgumentParser(
        description="Submit example tasks to the Task API and poll for completion.",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  %(prog)s                          # Use default API URL (localhost:8080)
  %(prog)s --url http://api:9000    # Use custom API URL
  %(prog)s --debug                  # Enable debug logging
        """,
    )
    parser.add_argument(
        "--url",
        default=DEFAULT_API_BASE_URL,
        help=f"Base URL of the Task API (default: {DEFAULT_API_BASE_URL})",
    )
    parser.add_argument(
        "--debug",
        action="store_true",
        help="Enable debug logging",
    )
    return parser.parse_args()


if __name__ == "__main__":
    args = parse_arguments()

    if args.debug:
        logging.getLogger().setLevel(logging.DEBUG)
        logger.debug("Debug logging enabled")

    try:
        exit_code = asyncio.run(main(args.url))
        sys.exit(exit_code)
    except KeyboardInterrupt:
        logger.warning("Script interrupted by user")
        sys.exit(130)
    except Exception as e:
        logger.exception("Unexpected error: %s", e)
        sys.exit(1)
