# ShowOffer

查询指定offer详情

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/offers/{{offer_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --offer_id
    required    string    path    合约ID,待查询合约的ID详情
```

## 请求示例

```bash
hcloud EDS ShowOffer --cli-profile=profileName --project_id=value --connector_id=value --instance_id=value --offer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offer_id
    string    合约id
  offer_name
    string    合约名称
  offer_resources.[N].resource_id
    string    资源id
  offer_resources.[N].resource_title
    string    资源名称
  offer_resources.[N].resource_type
    string    资源的文件类型
  offer_resources.[N].resource_category
    string    资源分类
  offer_resources.[N].use_control_policies_template.[N].action
    string    限制使用的操作
  offer_resources.[N].use_control_policies_template.[N].when
    object    限制使用时间
  offer_resources.[N].use_control_policies_template.[N].how_many
    integer    限制使用次数
  offer_resources.[N].use_control_policies_template.[N].where.[N]
    array<string>    限制地点列表
  offer_resources.[N].use_control_policies_template.[N].who.[N]
    array<string>    限制用户列表
  offer_resources.[N].use_control_policies_template.[N].application.[N]
    array<string>    限制应用列表
  offer_resources.[N].use_control_policies_template.[N].additional_attributes.{*}
    string    策略的扩展属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offer_id": "string",
  "offer_name": "string",
  "offer_resources": [
    {
      "resource_category": "FILE",
      "resource_id": "string",
      "resource_title": "string",
      "resource_type": "string",
      "use_control_policies_template": [
        {
          "action": "VIEW",
          "additional_attributes": {
            "{*}": "string"
          },
          "application": [
            "string"
          ],
          "how_many": 0,
          "when": {},
          "where": [
            "string"
          ],
          "who": [
            "string"
          ]
        }
      ]
    }
  ]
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
