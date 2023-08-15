#!/bin/bash
# 构建镜像并推送到目标registry

if ! command -v gum >/dev/null; then
  echo 'gum not found, please install gum first'
  exit 1
fi

function input_version() {
  local version
  version=$(
    gum input \
      --header='please input a version that will be in part of the image tag name eg: 1.2.0' \
      --placeholder="1.2.0" \
      --value="1.2.0"
  )
  echo "$version"
}



# 构建go镜像
# 参数： 1. 应用名
#      2. 工程路径
#      3. 编译类型(local,prod)
function build_image_go() {
  local target_dir
  local GROUP_NAME_TAG
  target_dir="."
  GROUP_NAME_TAG="swiss:latest"
  # --no-cache
  docker build -f "Dockerfile" "$target_dir" -t "$GROUP_NAME_TAG"
}

function main() {
  build_image_go
}

main
