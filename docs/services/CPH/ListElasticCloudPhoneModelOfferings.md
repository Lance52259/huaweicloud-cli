# ListElasticCloudPhoneModelOfferings

查询客户有权限的可用区，及可用区内支持的实例规格售卖状态列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/elastic-cloud-phone-model-offerings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CPH ListElasticCloudPhoneModelOfferings --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  models.[N].available_zone
    string    可用区
  models.[N].model_name
    string    弹性云手机实例规格名
  models.[N].sell_status
    string    弹性云手机实例规格的售卖状态。 sellout：售罄 available：可用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "available_zone": "br-iaas-odin1a",
      "model_name": "rc1.se",
      "sell_status": "available"
    }
  ],
  "request_id": "5aac6ab146ba76e5b12a3d00a03a9869"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
