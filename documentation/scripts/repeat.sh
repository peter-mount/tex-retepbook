#!/bin/bash
#
# Executes a command a number of times if the log states there are changes to labels
#
# ./scripts/repeat.sh $(BUILD) $* command...
BUILD="$1"
shift
JOBNAME="$1"
shift
COMMAND="$@"

LOGFILE="${BUILD}/${JOBNAME}.log"

# Log entry that indicates we should run again
LOGCHANGED="^LaTeX Warning: Label(s) may have changed"

# The maximum number of times to run the command.
# Local builds are limited to 3 as we are probably waiting to look
# but CI builds can take as long as needed so we limit those to 10
ATTEMPTS=3
if [[ -n "${CI}" ]]; then ATTEMPTS=10; fi

# Now run the command ATTEMPTS times
for i in $(seq 1 $ATTEMPTS)
do
  echo
  echo "${JOBNAME} Pass ${i} of ${ATTEMPTS}"
  echo
  # Run the command
  $COMMAND
  # Stop if no hints in the log we need to rebuild
  grep -q "${LOGCHANGED}" "${LOGFILE}" || exit 0
done

# Print a warning if the log still shows changes
grep -q "${LOGCHANGED}" "${LOGFILE}" && echo "WARNING: ${LOGFILE} still hints at possible changes to labels after ${ATTEMPTS} runs"
