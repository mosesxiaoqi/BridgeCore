#
FROM swr.ap-southeast-1.myhuaweicloud.com/starnest-dev/ffmpeg:latest
COPY /dist/app /
USER daemon:daemon
CMD ["./app"]
