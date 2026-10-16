# GetSingleVolumeDetail

查询单个云硬盘的详细信息


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --volume_id
    required    string    path    云硬盘数据库Id。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetSingleVolumeDetail --cli-profile=profileName --volume_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachments": [
    {
      "server_id": "111111",
      "server_name": "ecs-001",
      "server_status": "running"
    }
  ],
  "az_id": "4616189618054758401",
  "az_name": "az01",
  "config_type": "1",
  "data_type": 1,
  "id": "cdfec13e-93e7-470f-98f7-330e9aecb2e2",
  "indep_disk": false,
  "media_type": "SAN-SSD",
  "name": "0000",
  "project_id": "1111111111111",
  "size": 1,
  "status": "USE",
  "type": "normal",
  "used_size": 0.5,
  "user_id": "25217807164b4bdcb32f129d73dd2e72",
  "user_name": "user01"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
