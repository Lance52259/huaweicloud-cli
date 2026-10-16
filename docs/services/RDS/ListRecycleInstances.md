# ListRecycleInstances

查询回收站实例信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/recycle-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --limit
    required    integer    query    每页数据条数。取值范围[1, 50]。
  --offset
    required    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud RDS ListRecycleInstances --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "created_at": "2022-12-26T03:38:10+0000",
      "data_vip": "192.168.226.188",
      "deleted_at": "2023-01-09T08:57:10+0000",
      "engine_name": "mysql",
      "engine_version": "5.7.38",
      "enterprise_project_id": "0",
      "ha_mode": "Ha",
      "id": "b7dea08c0f0e4fed9f1951fff9013639in01",
      "is_serverless": false,
      "name": "rds-8b86",
      "pay_model": "0",
      "recycle_backup_id": "e8e3c329c20442f5aec21b95a8cdaa52br01",
      "recycle_status": "COMPLETED",
      "retained_until": "2023-01-16T09:20:48+0000",
      "volume_size": 80,
      "volume_type": "SSD"
    },
    {
      "created_at": "2022-12-26T06:17:58+0000",
      "data_vip": "192.168.2.24",
      "deleted_at": "2023-01-09T08:56:49+0000",
      "engine_name": "mysql",
      "engine_version": "5.7.38",
      "enterprise_project_id": "0",
      "ha_mode": "Ha",
      "id": "cc6d0dff4a9145d0a1335c35a866de23in01",
      "is_serverless": false,
      "name": "rds-82b2",
      "pay_model": "0",
      "recycle_backup_id": "3f35a348ae0943979bd302a9788f49e7br01",
      "recycle_status": "COMPLETED",
      "retained_until": "2023-01-16T09:20:45+0000",
      "volume_size": 200,
      "volume_type": "SSD"
    }
  ],
  "total_count": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
