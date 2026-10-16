# ListAvailableRdsList

查询创建逻辑库可选取的数据库实例列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/rds`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于1000]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListAvailableRdsList --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    数据库实例 ID。
  instances.[N].projectId
    string    数据库实例所在租户在某一region下的project ID。
  instances.[N].status
    string    数据库实例状态。
  instances.[N].name
    string    数据库实例名称。
  instances.[N].engineName
    string    数据库实例引擎名称。
  instances.[N].engineSoftwareVersion
    string    数据库实例引擎版本。
  instances.[N].privateIp
    string    数据库实例内网连接地址。
  instances.[N].mode
    string    数据库实例类型（主备或单机）。
  instances.[N].port
    integer    数据库实例端口。
  instances.[N].azCode
    string    可用区。
  instances.[N].timeZone
    string    时区。
  offset
    integer    分页参数: 起始值。
  limit
    integer    分页参数：每页多少条。
  total
    integer    集合总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "azCode": "az1xahzaz1xahz",
      "engineName": "mysql",
      "engineSoftwareVersion": 5.7,
      "id": "c6f68fed9e74478c8679479a07d7d568in01",
      "mode": "Ha",
      "name": "test-ddm-no-delete-test01-00",
      "port": 3306,
      "privateIp": "192.168.23.97",
      "projectId": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "status": "normal",
      "timeZone": "UTC+08: 00"
    },
    {
      "azCode": "az1xahzaz1xahz",
      "engineName": "mysql",
      "engineSoftwareVersion": 5.7,
      "id": "337e2598c2a64cb5935079f85996731din01",
      "mode": "Ha",
      "name": "test-ddm-no-delete-test01",
      "port": 3306,
      "privateIp": "192.168.23.221",
      "projectId": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "status": "normal",
      "timeZone": "UTC+08: 00"
    }
  ],
  "limit": 6,
  "offset": 0,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
