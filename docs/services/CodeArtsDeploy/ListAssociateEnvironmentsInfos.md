# ListAssociateEnvironmentsInfos

查询主机集群关联环境信息。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/resources/host-groups/{{group_id}}/environments/infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --page_index
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页查询条数
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListAssociateEnvironmentsInfos --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  total
    integer    关联环境总数量
  result.[N].id
    string    环境id
  result.[N].name
    string    环境名称
  result.[N].app_id
    string    应用id
  result.[N].app_name
    string    应用名称
  result.[N].project_id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "app_id": "8ddf0566c1784da29faac80516fa8425",
      "app_name": "虚机部署更新",
      "id": "54e5b8b0d10148cc96142ac9d6c1c1f6",
      "name": "更新测试环境",
      "project_id": "7e6caf3cd9a64d5b8ea451e38221892e"
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
