#!/bin/bash

BUILD_STATUS=$1
text='{
  "parse_mode": "markdown",
  "chat_id": '${CHAT_ID}',
  "text": "*应用*：['${RELEASE_NAME}']('${repository_url}')
---
任务：[#'$BUILD_NUMBER']('${JOB_URL}')
状态：'$BUILD_STATUS'
执行人：'$BUILD_PEOPLE'
版本号：'${BRANCH}'
[点击查看详细日志]('$BUILD_URL'console)",
"disable_web_page_preview": ture}'

curl -X POST -H 'Content-Type: application/json' -d "$text" $TG_BOT
