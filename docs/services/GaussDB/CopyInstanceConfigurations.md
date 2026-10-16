# CopyInstanceConfigurations

复制实例参数组。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/configurations/{{configuration_id}}/copy`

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
  --configuration_id
    required    string    path    参数组ID。
    
    通过调用[查询实例详情信息](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfo.html)接口获取。
    
    请求响应成功后在响应消息体中包含的“configuration_id”的值即为configuration_id值。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --name
    required    string    body    复制后的参数模板名称。
    
    取值范围：长度1到64个字符之间，区分大小写字母，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。
  --description
    optional    string    body    复制后的参数模板描述。默认为空。
    
    取值范围：描述不能超过256个字符，且不能包含回车和特殊字符 ! < " = ' > &。
```

## 请求示例

1. 执行 `hcloud GaussDB CopyInstanceConfigurations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CopyInstanceConfigurations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "configuration_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CopyInstanceConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration_id
    string    参数模板ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_id": "c82d8c54c4c7416a946f58d9ee89ed8epr07"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
