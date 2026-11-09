# ListNodes

功能描述：用户可以使用该接口查询联盟可信节点（包含聚合节点和计算节点）列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].create_time
    string    创建时间
  lists.[N].ha_mode
    string    主备模式，ACTIVE.主，STANDBY.备
  lists.[N].ne_deploy_type
    string    网元部署类型，CCE.容器集群部署，IEF.边缘部署
  lists.[N].ne_node_type
    string    节点类型,AGENT.计算节点，AGG.聚合节点，AGG_MANAGER.聚合器管理节点,SERVER.控制节点
  lists.[N].ne_status
    string    网元状态，INIT.初始化,UNKNOWN.未知,OFFLINE.离线,ONLINE.在线,FAULT.故障,TRUSTING.互信中,TRUST.已互信
  lists.[N].node_id
    string    节点id
  lists.[N].node_name
    string    节点名称
  lists.[N].partner_alias
    string    合作方别名
  lists.[N].update_time
    string    更新时间
  total
    integer    总记录数
```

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
