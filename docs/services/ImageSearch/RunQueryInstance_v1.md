# RunQueryInstance

查看用户指定实例详细信息。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/{{instance_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_name
    required    string    path    实例名称。
```

## 请求示例

```bash
hcloud ImageSearch RunQueryInstance/v1 --cli-profile=profileName --project_id=value --instance_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    模型展示名或领域名称。
  desc
    string    描述。
  registerDate
    integer    注册时间。
  expiredDate
    integer    过期时间，-1表示永不过期。
  level
    integer    规格，即实例的图片数量规格，默认为30000000（单位：张）。
  tags.[N]
    array<string>    图片自定义标签。
  status
    string    实例的状态，有以下状态信息：
      - NORMAL：正常。
      - ARREARAGE：欠费。
      - CREATION：创建中。
      - CREATION_FAILD：创建失败。
      - DELETING：删除中。
      - DELETING_FAILED：删除失败。
      - ABNORMAL：异常。
  instanceName
    string    实例名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desc": "register service for instance test.",
  "domain": "model description",
  "expiredDate": 1530848365207,
  "instanceName": "test-instance",
  "level": 30000000,
  "registerDate": 1529377136279,
  "status": "NORMAL",
  "tags": [
    "tag1",
    "tag2"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.0004",
  "error_msg": "The authentication token is abnormal."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
