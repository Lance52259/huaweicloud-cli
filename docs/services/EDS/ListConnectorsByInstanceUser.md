# ListConnectorsByInstanceUser

按空间用户查询连接器列表

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/user-connectors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999<br>（当前华为云规范防止单页返回过大）
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud EDS ListConnectorsByInstanceUser --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  entities.[N].connector_id
    string    连接器ID
  entities.[N].connector_name
    string    连接器名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entities": [
    {
      "connector_id": "string",
      "connector_name": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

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
