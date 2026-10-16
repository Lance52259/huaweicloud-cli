# ListRecordsCount

获取问卷答题统计数

- 云服务：Expert（Expert）
- 接口版本：v1
- 请求方式：`POST /v1/papers/records-count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --paper_ids.[N]
    optional    array<string>    body    问卷ID
```

## 请求示例

1. 执行 `hcloud Expert ListRecordsCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Expert ListRecordsCount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "paper_ids": [
      {}
    ]
  }
}
```

```bash
hcloud Expert ListRecordsCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records_count.[N].paper_id
    string    问卷ID
  records_count.[N].count
    integer    回收数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records_count": [
    {
      "count": 6332,
      "paper_id": "3b1ca96728264c839cXXXXXXXXX...."
    },
    {
      "count": 1,
      "paper_id": "faas4234232342342839cXXXXXXXXX...."
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV_EP.242",
  "error_msg": "无权访问该问卷"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEV.EXPERT_00001500",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
