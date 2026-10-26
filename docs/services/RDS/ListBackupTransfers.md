# ListBackupTransfers

查询转储任务列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/transfer-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --begin_time
    optional    integer    query    开始时间戳
  --end_time
    optional    integer    query    结束时间戳
  --filter_content
    optional    string    query    筛选关键字
  --filter_field
    optional    string    query    筛选字段
  --limit
    optional    integer    query    查询记录数
  --offset
    optional    integer    query    分页页码
  --order_field
    optional    string    query    排序字段
  --order_rule
    optional    string    query    排序规则
  --transfer_type
    optional    string    query    转储任务类型，默认为manual
    manual:手动转储任务
    auto:自动转储任务
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListBackupTransfers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListBackupTransfers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "filter_content": "value",
    "filter_field": "value",
    "limit": 1,
    "offset": 1,
    "order_field": "value",
    "order_rule": "value",
    "transfer_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListBackupTransfers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 3,
  "transfer_list": [
    {
      "begin_time": 1741171386518,
      "destination": "obs-4144",
      "end_time": 1741171389039,
      "file_name": "test/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    },
    {
      "begin_time": 1741171082762,
      "destination": "obs-rdstest1",
      "end_time": 1741171087592,
      "file_name": "0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    },
    {
      "begin_time": 1741166966484,
      "destination": "obs-rdstest1",
      "end_time": 1741166970807,
      "file_name": "0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
