# CreateDeviceCertificate

该接口用于创建GB/T28181凭证，该凭证用于GB/T28181设备注册时使用。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/credentials/codes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --password
    required    string    body    凭证密码。长度为8位～32位的字符串，至少包含以下三种字符：大写字母、小写字母、数字和特殊字符（@#_-*）。密码不能与凭证用户名相同，也不能与用户名的倒序相同。
  --username
    required    string    body    凭证用户名，全局唯一。
    - 当type为NORMAL（非匿名）时，该参数必选。
    - 当type为ANONYMOUS（匿名）时，该参数被忽略。长度为1～32，可以包含字母、数字，不能包含其他的特殊字符。
  --description
    optional    string    body    凭证描述，长度不超过500个字符。
  --type
    optional    string    body    凭证类型，可选值如下。
    - NORMAL：非匿名，表示当使用该凭证作为设备凭证时，使用凭证指定的username作为用户名。
    - ANONYMOUS：匿名，表示当使用该凭证作为设备凭证时，使用设备的ID作为用户名。
    
    不区分大小写，该参数默认值为NORMAL。
```

## 请求示例

1. 执行 `hcloud VIS CreateDeviceCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS CreateDeviceCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "password": "value",
    "type": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VIS CreateDeviceCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  username
    string    凭证用户名。
  description
    string    凭证描述。
  type
    string    凭证类型。
  created_at
    string    凭证创建时间。
  updated_at
    string    凭证更新时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2018-10-25T11:45:01Z",
  "description": "this is for device.",
  "type": "normal",
  "updated_at": "2018-10-25T11:45:01Z",
  "username": "0000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "The request param is wrong, name contains illegal characters."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
