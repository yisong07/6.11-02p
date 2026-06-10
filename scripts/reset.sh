#!/bin/bash

echo "重置数据库..."
rm -f ./data/shortvideo.db

echo "重新初始化..."
go run ./src/cmd reset

echo "重置完成！"