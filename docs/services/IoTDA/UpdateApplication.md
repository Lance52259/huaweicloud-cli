# UpdateApplication

应用服务器可以调用此接口更新资源空间的名称

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/apps/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --app_id
    required    string    path    **参数说明**：资源空间ID，唯一标识一个资源空间，由物联网平台在创建资源空间时分配。资源空间对应的是物联网平台原有的应用，在物联网平台的含义与应用一致，只是变更了名称。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --app_name
    optional    string    body    **参数说明**：资源空间名称。
    **取值范围**：长度不超过64，允许中文、字母、数字、下划线（_）、连接符（-）等一些特殊字符的组合。
```

## 请求示例

```bash
hcloud IoTDA UpdateApplication --cli-profile=profileName --project_id=value --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    资源空间ID，唯一标识一个资源空间，由物联网平台在创建资源空间时分配。资源空间对应的是物联网平台原有的应用，在物联网平台的含义与应用一致，只是变更了名称。
  app_name
    string    资源空间名称。
  create_time
    string    资源空间创建时间，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  default_app
    boolean    是否为默认资源空间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "0ab87ceecbfc49acbcc8d5acdef3c68c",
  "app_name": "testApp",
  "create_time": "20151212T121212Z",
  "default_app": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
