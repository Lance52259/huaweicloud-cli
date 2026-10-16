# ListPolicies

本接口用于查询指定通道的权限策略列表。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    通道名称。
```

## 请求示例

```bash
hcloud DIS ListPolicies --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stream_id
    string    通道唯一标识符。
  rules.[N].principal
    string    授权用户ID。
  rules.[N].principal_name
    string    授权用户名。
    
    如果授权给租户下的所有子用户，格式为：domainName.*；如果授权给租户下的指定子用户，则格式为：domainName.userName
  rules.[N].action_type
    string    授权操作类型。
    
    - putRecords：上传数据。
    - getRecords：下载数据。
  rules.[N].effect
    string    授权影响类型。
    
    - accept：允许该授权操作。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "action_type": "putRecords",
      "effect": "accept",
      "principal": "3b3f237122574xxxxb74482ae11005ba.*",
      "principal_name": "anotherusername"
    }
  ],
  "streamId": "CiFdELMr0401K9GGZlp"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
