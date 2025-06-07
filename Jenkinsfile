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
    sh 'make -C documentation clean'
  }
  stage("Build") {
    sh 'make -C documentation all'
  }
  stage("archiveArtifacts") {
    archiveArtifacts artifacts: 'documentation/build/*.pdf'
  }
}
