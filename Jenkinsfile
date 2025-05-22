properties([
  buildDiscarder(
    logRotator(
      artifactDaysToKeepStr: '',
      artifactNumToKeepStr: '',
      daysToKeepStr: '',
      numToKeepStr: '10'
    )
  ),
  disableConcurrentBuilds(),
  disableResume(),
  pipelineTriggers([
    cron("H H * * *")
  ])
])
node("tex") {
  stage("Checkout") {
    checkout scm
  }
  stage("Clean") {
    sh 'make clean'
  }
  stage("Build") {
    sh 'make all'
  }
  stage("archiveArtifacts") {
    archiveArtifacts artifacts: 'documentation/build/*.pdf'
  }
}
