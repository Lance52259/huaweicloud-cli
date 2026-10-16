# ListSubscriptions

查询实例订阅信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --is_cloud
    optional    boolean    query    订阅服务器来源 
    true：订阅服务器为云上实例 
    false：订阅服务器非云上实例 
    不传该参数（null）：全部订阅
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --publication_id
    optional    string    query    发布id。不为空则查询该发布下的订阅；为空（null）则查询实例本地订阅。
  --publication_name
    optional    string    query    发布名（模糊匹配）
  --subscription_db_name
    optional    string    query    订阅数据库名（模糊匹配）
```

## 请求示例

1. 执行 `hcloud RDS ListSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_cloud": true,
    "limit": 1,
    "offset": 1,
    "publication_id": "value",
    "publication_name": "value",
    "subscription_db_name": "value"
  }
}
```

```bash
hcloud RDS ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subscriptions": [
    {
      "id": "0ed50e2f-6358-4e95-b3c6-199a11a35609",
      "is_cloud": true,
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "8c01f1e3-3e09-4d2d-a5d9-8f754fc0277f"
      },
      "publication_id": "37af1c72-af84-460c-bf93-be6913e4ad1b",
      "publication_name": "pub_dbtest0103a",
      "publication_subscription": {
        "subscription_instance_id": "d2bd5708ad624988a54e02fd5fa0c705in04",
        "subscription_instance_ip": "172.168.11.22",
        "subscription_instance_name": "rds-instance-0102"
      },
      "status": "normal",
      "subscription_database": "sub_database",
      "subscription_type": "push"
    },
    {
      "id": "83e3e2e7-2610-4890-b4c9-fa2cb924a90e",
      "is_cloud": false,
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "8c01f1e3-3e09-4d2d-a5d9-8f754fc0277f"
      },
      "publication_id": "37af1c72-af84-460c-bf93-be6913e4ad1b",
      "publication_name": "pub_dbtest0103a",
      "publication_subscription": {
        "subscription_instance_id": "baaede94ce354dbfa8eeef7d99550ed4in04",
        "subscription_instance_ip": "192.168.0.1",
        "subscription_instance_name": "local-instance-0102"
      },
      "status": "normal",
      "subscription_database": "sub_local_database",
      "subscription_type": "push"
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
