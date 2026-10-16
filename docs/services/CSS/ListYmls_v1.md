# ListYmls

该接口用于获取当前集群现有的参数配置列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
```

## 请求示例

```bash
hcloud CSS ListYmls/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations
    object    集群参数配置列表。该对象中key值以具体获取为准，value拥有以下属性。
    - id:  参数配置ID。
    - key: 参数名称。
    - vlaue:  参数值。
    - defaultValue:  参数默认值。
    - regex:  参数约束限制。
    - desc:  参数中文描述。
    - type:  参数类型描述。
    - moduleDesc: 参数功能中文描述。
    - modifyEnable: 参数是否可修改 true： 可以修改。 false：不可修改。
    - enableValue: 参数支持修改的值。
    - fileName: 参数存在的文件名称。默认为elasticsearch.yml。
    - version:  版本信息。
    - descENG: 参数英文描述。
    - moduleDescENG:  参数功能英文描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": {
    "http.cors.allow-credentials": {
      "defaultValue": "false",
      "desc": "跨域访问是否返回头部的Access-Control-Allow-Credentials，布尔类型，包括true和false",
      "descENG": "Whether to return the Access-Control-Allow-Credentials of the header during cross-domain access. The value is a Boolean value and the options are true and false.",
      "enableValue": "true,false",
      "fileName": "elasticsearch.yml",
      "id": "b462d13c-294b-4e0f-91d3-58be2ad02b99",
      "key": "http.cors.allow-credentials",
      "modifyEnable": "true",
      "moduleDesc": "跨域访问",
      "moduleDescENG": "Cross-domain Access",
      "regex": "^(true|false)$",
      "type": "Boolean",
      "value": "false",
      "version": null
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
