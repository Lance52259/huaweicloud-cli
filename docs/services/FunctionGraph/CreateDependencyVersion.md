# CreateDependencyVersion

创建依赖包版本

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/dependencies/version`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --depend_type
    required    string    body    导入类型，目前支持obs和zip。
  --name
    required    string    body    依赖包名称。必须以大、小写字母开头，以字母或数字结尾，只能由字母、数字、下划线、点和中划线组成，长度不超过96个字符。
  --runtime
    required    string    body    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  --depend_file
    optional    string    body    depend_type为zip类型时必填，为文件流格式,需要base64编码zip文件。上传的文件大小限制为40M，如超过40M，请通过OBS上传。
  --depend_link
    optional    string    body    depend_type为obs类型时，依赖包在obs的存储地址。
  --description
    optional    string    body    依赖包描述，不超过512个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph CreateDependencyVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateDependencyVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "depend_file": "UEsDBBQACAgIAGB/kVAAAAAAAAAAAAAAAAA",
    "depend_link": "https://{bucket}.{obs_endpoint}",
    "depend_type": "zip",
    "description": "smn python sdk",
    "name": "pillow-7.1.2",
    "runtime": "Java8"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph CreateDependencyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    依赖包版本ID。
  owner
    string    依赖包拥有者。
  link
    string    依赖包在obs的存储地址。
  runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  etag
    string    依赖包唯一标志。
  size
    integer    依赖包大小。
  name
    string    依赖包名。
  description
    string    依赖包描述。
  file_name
    string    依赖包文件名。
  version
    integer    依赖包版本号
  dep_id
    string    依赖包ID
  last_modified
    integer    依赖包更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dep_id": "edbd67fa-f107-40b3-af75-a85f0577ad61",
  "description": "python支持kafka操作的库",
  "etag": "83863be4b6c3a86aef995dbc83aae68f",
  "file_name": "python-kafka.zip",
  "id": "4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3",
  "last_modified": 1660029887,
  "link": "https://{bucket}.{obs_endpoint}/depends/****/4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3.zip",
  "name": "python-kafka",
  "owner": "*****",
  "runtime": "Python3.6",
  "size": 577118,
  "version": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
