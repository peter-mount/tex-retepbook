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
  stage("Volume 0") {
    sh 'make vol0.pdf'
  }
}
