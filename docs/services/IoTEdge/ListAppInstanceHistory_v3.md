# ListAppInstanceHistory

应用服务器可调用此接口查询应用实例的历史版本列表。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clusters/{{cluster_id}}/app-instances/{{app_instance_id}}/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_instance_id
    required    string    path    应用实例ID
  --cluster_id
    required    string    path    边缘集群ID
  --namespace
    optional    string    query    命名空间
```

## 请求示例

```bash
hcloud IoTEdge ListAppInstanceHistory/v3 --cli-profile=profileName --project_id=value --app_instance_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  history.[N].app_id
    string    应用ID
  history.[N].app_version
    string    应用版本号
  history.[N].version
    string    应用实例历史版本号
  history.[N].values
    object    应用实例chart配置
  history.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history": [
    {
      "app_id": "string",
      "app_version": "string",
      "update_time": "string",
      "values": {},
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
