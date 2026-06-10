#!/bin/bash

echo "初始化数据库..."
mkdir -p ./data

echo "运行 seed 命令..."
go run ./src/cmd seed

echo "初始化完成！"