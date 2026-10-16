# ListClickHouseInstanceNode

查询错误日志、慢日志节点信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ListClickHouseInstanceNode --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_list.[N].node_id
    string    ClickHouse实例节点id。
  node_list.[N].node_name
    string    ClickHouse实例节点名称。
  node_list.[N].role
    string    节点主备角色。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_list": [
    {
      "node_id": "f1a5641d62f44803ac38ffefed0e4736no07",
      "node_name": "gauss-htap-node01",
      "role": "slave"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
