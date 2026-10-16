# UpdateFunctionCode

修改指定的函数的代码。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/code`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --code_type
    required    string    body    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
  --code_encrypt_kms_key_id
    optional    string    body    用于用户代码加密的kms主秘钥ID。
  --code_filename
    optional    string    body    函数的文件名，当CodeType为jar/zip时必须提供该字段，inline和obs不需要提供。
  --code_url
    optional    string    body    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  --depend_version_list.[N]
    optional    array<string>    body    依赖版本id列表
  --func_code.file
    optional    string    body    函数代码，如果不为空必须进行base64编码，为空时使用默认的代码。
  --func_code.link
    optional    string    body    函数代码链接。
```

## 请求示例

1. 执行 `hcloud FunctionGraph UpdateFunctionCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph UpdateFunctionCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code_encrypt_kms_key_id": "value",
    "code_filename": "value",
    "code_type": "value",
    "code_url": "value",
    "depend_version_list": [
      {}
    ],
    "func_code": {
      "file": "value",
      "link": "value"
    }
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph UpdateFunctionCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  func_urn
    string    函数的URN（Uniform Resource Name），唯一标识函数。
  func_name
    string    函数名称。
  domain_id
    string    域名id。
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
  code_type
    string    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
  code_url
    string    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  code_filename
    string    函数的文件名，当CodeType为jar/zip时必须提供该字段，inline和obs不需要提供。
  code_size
    integer    函数大小，单位：字节。
  digest
    string    函数代码SHA512 hash值，用于判断函数是否变化。
  last_modified
    string    函数最后一次更新时间。
  func_code.file
    string    函数代码，如果不为空必须进行base64编码，为空时使用默认的代码。
  func_code.link
    string    函数代码链接。
  depend_list.[N]
    array<string>    依赖id列表
  depend_version_list.[N]
    array<string>    依赖版本id列表
  strategy_config.concurrency
    integer    单函数最大实例数，v1取值0和-1，v2取值-1到1000
    -1代表该函数实例数无限制
    0代表该函数被禁用
  strategy_config.concurrent_num
    integer    单实例并发数，v2版本才支持，取值1到1000
  dependencies.[N].id
    string    依赖包版本ID。
  dependencies.[N].owner
    string    依赖包属主的domainId。
  dependencies.[N].link
    string    依赖包在OBS上的链接。
  dependencies.[N].runtime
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
  dependencies.[N].etag
    string    依赖包的md5值
  dependencies.[N].size
    integer    依赖包大小。
  dependencies.[N].name
    string    依赖包名称。
  dependencies.[N].description
    string    依赖包描述。
  dependencies.[N].file_name
    string    依赖包文件名，如果创建方式为zip时。
  dependencies.[N].version
    integer    依赖包版本编号。
  dependencies.[N].dep_id
    string    依赖包ID
  dependencies.[N].last_modified
    integer    依赖包最后一次更新时间。
  code_encrypt_kms_key_id
    string    用于用户代码加密的kms主秘钥ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code_filename": "index.js",
  "code_size": 245,
  "code_type": "inline",
  "digest": "39d51ae334ffb239037e194159f4cc9cec31086719aa73db7d0a608343121a290f7115693e008bd01cb12b99a803856e83aa96173b26c528c41cfed18267e08f",
  "domain_id": "14ee2e3501124efcbca7998baa24xxxx",
  "func_code": {
    "file": "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIoZXZlbnQsIGNvbnRleHQpOgogICAgb3V0cHV0ID0gJ0hlbGxvIE1zZyBmb3IgbW9kaWZ5OiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIGFrID0gY29udGV4dC5nZXRBY2Nlc3NLZXkoKQogICAgc2sgPSBjb250ZXh0LmdldFNlY3JldEtleSgpCiAgICB0b2tlbiA9IGNvbnRleHQuZ2V0VG9rZW4oKQogICAgcHJpbnQgJ2FrOicgKyBhawogICAgcHJpbnQgJ3NrOicgKyBzawogICAgcHJpbnQgJ3Rva2VuOicgKyB0b2tlbgogICAgcmV0dXJuIG91dHB1dAo+C0NLTqLwKImNCTgBMSn5SC+UbkysuKp1Bj7JQqxds+5p7La/ew4RBTp8IusZ/k2qmqvCDdoBY0ywYCl+RgctnLbTS6hLLj9sNyKoVXiXb1BLAQIeAwoAAAAIAAhYOU8ssPQsgwAAALYAAAAIAAAAAAAAAAAAAADzAgAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAACpAAAAAAA=",
    "link": ""
  },
  "func_name": "test",
  "func_urn": "urn:fss:xxxxxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test:latest",
  "last_modified": "2019-09-25T19:02:17+08:00",
  "runtime": "Node.js6.10",
  "strategy_config": {
    "concurrency": -1
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1052",
  "error_msg": "Not found the function version"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
