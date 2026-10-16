# ListNodes

功能描述：用户可以使用该接口查询联盟可信节点（包含聚合节点和计算节点）列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
```

## 请求示例

```bash
hcloud TICS ListNodes --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "create_time": "2022-11-09T14:33:21.000+00:00",
      "ne_deploy_type": "CCE",
      "ne_node_type": "AGENT",
      "ne_status": "TRUST",
      "node_id": "4ad46f57d7d94772a7b8bc9ea498140c",
      "node_name": "agent_4637",
      "partner_alias": "tics02",
      "update_time": "2022-11-09T14:33:29.000+00:00"
    },
    {
      "create_time": "2022-11-08T14:30:51.000+00:00",
      "ne_deploy_type": "CCE",
      "ne_node_type": "AGG",
      "ne_status": "TRUST",
      "node_id": "1258f54f3f044a77b1727844ded89e72",
      "node_name": "100.93.6.52",
      "update_time": "2022-11-08T14:30:51.000+00:00"
    },
    {
      "create_time": "2022-11-06T11:42:41.000+00:00",
      "ha_mode": "STANDBY",
      "ne_deploy_type": "CCE",
      "ne_node_type": "AGG_MANAGER",
      "ne_status": "INIT",
      "node_id": "5f9e5414b4fb4e8fae80857a65807eb1",
      "node_name": "10.247.117.119",
      "update_time": "2022-11-06T11:42:41.000+00:00"
    },
    {
      "create_time": "2022-11-06T11:42:33.000+00:00",
      "ne_deploy_type": "CCE",
      "ne_node_type": "AGG",
      "ne_status": "TRUST",
      "node_id": "8e8d878701c747dda739c37273d3d712",
      "node_name": "100.93.6.52",
      "update_time": "2022-11-06T11:42:33.000+00:00"
    },
    {
      "create_time": "2022-11-05T11:15:08.000+00:00",
      "ha_mode": "ACTIVE",
      "ne_deploy_type": "CCE",
      "ne_node_type": "AGG_MANAGER",
      "ne_status": "TRUST",
      "node_id": "2ec9ac500b2740ee8bdd95e7da9e94f4",
      "node_name": "10.247.118.105",
      "update_time": "2022-11-05T12:32:01.000+00:00"
    }
  ],
  "total": 5
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
