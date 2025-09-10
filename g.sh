#!/bin/bash

# 每批处理的文件数
BATCH_SIZE=100
# 统计总数和初始化变量
ALL_FILES=$(find static -type f -name "*.md" | sort)
TOTAL_FILES=$(echo "$ALL_FILES" | wc -l)
START=1

echo "Total .md files: $TOTAL_FILES"

while [ $START -le $TOTAL_FILES ]; do
    END=$((START+BATCH_SIZE-1))
    FILES=$(echo "$ALL_FILES" | sed -n "${START},${END}p")
    if [ -z "$FILES" ]; then
        break
    fi
    # add 本批文件
    echo "$FILES" | xargs git add
    # 提交
    git commit -m "Add static .md files batch ${START}-${END}"
    # 推送
    git push origin main
    # 下一批
    START=$((END+1))
done

echo "All batches pushed!"