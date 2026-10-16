# ListPostgresqlHbaInfoHistory

查询实例的pg_hba.conf文件修改历史

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/hba-info/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --end_time
    optional    string    query    结束时间,不传默认当前时间（UTC时区）
  --start_time
    optional    string    query    开始时间,不传默认当天0点（UTC时区）
```

## 请求示例

```bash
hcloud RDS ListPostgresqlHbaInfoHistory --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "after_confs": [
      {
        "address": "0.0.0.0/0",
        "database": "all",
        "mask": "",
        "method": "md5",
        "priority": 0,
        "type": "hostssl",
        "user": "all"
      }
    ],
    "before_confs": [
      {
        "address": "0.0.0.0/0",
        "database": "all",
        "mask": "",
        "method": "md5",
        "priority": 0,
        "type": "host",
        "user": "all"
      }
    ],
    "fail_reason": "",
    "status": "successs",
    "time": "2023-08-01 09:00:00"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
