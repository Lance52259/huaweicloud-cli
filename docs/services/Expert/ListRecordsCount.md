# ListRecordsCount

获取问卷答题统计数

- 云服务：Expert（Expert）
- 接口版本：v1
- 请求方式：`POST /v1/papers/records-count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --paper_ids.[N]
    optional    array<string>    body    问卷ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Expert ListRecordsCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Expert ListRecordsCount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "paper_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Expert ListRecordsCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
