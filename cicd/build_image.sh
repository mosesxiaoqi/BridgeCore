#!/bin/bash
 
cp Dockerfile_tmp Dockerfile
docker pull $CI_APPLICATION_REPOSITORY:builder ||  (docker build -t $CI_APPLICATION_REPOSITORY:builder -f ./Dockerfile_base ..; docker push $CI_APPLICATION_REPOSITORY:builder)

# docker build --build-arg token=$GIT_RO_PWD \
docker build --build-arg CI_APPLICATION_REPOSITORY=$CI_APPLICATION_REPOSITORY \
  -t $CI_APPLICATION_REPOSITORY:$CI_APPLICATION_TAG \
  -f Dockerfile ..
