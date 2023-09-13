#!/usr/bin/env zsh

for (( ; ; ))
do
  ./swiss twt fetch-publish -c 6 \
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
        -u xinwendiaocha

  echo 'sleep for a while'
  # 60 seconds * 15 = 900
  sleep 1800
done

