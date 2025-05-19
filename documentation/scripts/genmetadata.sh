#!/bin/bash
#
# Generate metadata.tex which holds details about our build
#

METADATA=metadata.tex
if [[ ! -e ${METADATA} ]]
then
  echo "Generating ${METADATA}"

  # The GIT repository version. If this ends with dirty it means the repo has changes or files not in the repo
  #
  VERSION=$(git describe --match nopenopenope --always --long --dirty --abbrev=6)

  if [[ -n "${CI}" ]]; then
    BRANCH="${BRANCH_NAME}"
    if [[ "${BRANCH}" = "master" ]]; then BRANCH="main";fi
      VERSION="${VERSION}-${BRANCH}-${NODE_NAME}-${BUILD_NUMBER}"
    else
      VERSION="${VERSION}-local"
  fi

  # Now output the metadata
  (
    # The document version
    echo "\setDocVersion{${VERSION}}"
  ) > ${METADATA}

fi

