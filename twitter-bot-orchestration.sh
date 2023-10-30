#!/usr/bin/env zsh

for (( ; ; ))
do
  ./swiss twt fetch-publish -c 10 \
        -r wss://freerelay.xyz \
        -r wss://relay.damus.io \
        -r wss://relayable.org \
        -u seanwei001 \
        -u newsNZcn \
        -u baiyiziwm \
        -u manu_manyu \
        -u nekoiroiro \
        -u IY8NLpYOi4EenpU \
        -u wokanhaoni \
          -u yui8jer \
        -u coser57900470 \
        -u coser_BOSS \
        -u HuarenNews \
        -u SupFin \
        -u CAPy9iUiGOJqqFG \
        -u zcwzhy \
        -u weibo_read  \
        -u zhbl01      \
        -u douban_one  \
        -u Maoshen0407 \
        -u bbyk666     \
        -u xinwendiaocha

  echo 'sleep for a while'
  # 60 seconds * 15 = 900
  sleep 1800
done

