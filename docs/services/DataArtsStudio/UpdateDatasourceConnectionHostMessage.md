# UpdateDatasourceConnectionHostMessage

该API用于在DLI资源组网络连接中修改数据源主机信息，仅支持全量覆盖。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/migration/instances/{{instance_id}}/connections/{{connection_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --connection_id
    required    string    path    连接ID，用于标识资源组网络连接的UUID。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --hosts.[N].ip
    required    string    body    主机对应的IPv4地址。
  --hosts.[N].name
    required    string    body    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hosts": [
      {
        "ip": "192.168.0.2",
        "name": "ecs-97f8-0001"
      }
    ]
  },
  "path": {
    "connection_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMR.00002",
  "error_msg": "参数错误。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
