# InstallApp

调用此接口可以向云机实例批量安装app。
接口返回当前安装任务的task_id，此task_id有固定前缀“ZGCA”。
用户根据返回的task_id，调用GetTask实例执行任务查询接口去查询执行结果。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/app/install`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --biz_type
    required    string    body    安装包类型，示例：apk，目前只支持apk应用安装
  --content_md5
    required    string    body    apk文件的md5值校验，不為空即可，示例:fghfg
  --content_type
    required    string    body    传输方式，1：obs，目前只支持obs下载，示例：application/octet-stream
  --file_name
    required    string    body    文件名称（包括后缀），示例：meituan.apk
  --install_package_url
    required    string    body    apk包的obs下载链接url
  --instance_id_list.[N]
    required    array<string>    body    云机实例列表
  --object_name
    required    string    body    安装后的应用包名，示例：com.tencent.mm
  --object_size
    required    string    body    应用大小，示例：120，单位MB
  --object_version
    required    string    body    应用包版本号，示例：8.0.58
  --fast_install
    optional    string    body    安装类型。0：普通安装，1：快速安装
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooPhone InstallApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone InstallApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "biz_type": "apk",
    "content_md5": "fghfg",
    "content_type": "application/octet-stream",
    "fast_install": 0,
    "file_name": "meituan.apk",
    "install_package_url": "string",
    "instance_id_list": [
      {}
    ],
    "object_name": "com.tencent.mm",
    "object_size": 120,
    "object_version": "8.0.58"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooPhone InstallApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.cmd_jobs.[N].instance_id
    string    实例列表
  data.cmd_jobs.[N].job_id
    string    异步命令任务id
  data.task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "cmd_jobs": [
      {
        "instance_id": "XvH39QVW",
        "job_id": "L0XM9bL0sFoKJo-6BEjFzN6ut2jsoH_1"
      },
      {
        "instance_id": "Vpp8rC4Y",
        "job_id": "1564567b8bab40f34711234cb80d0123"
      }
    ],
    "task_id": "ZGCAorI8ocwK7U7_t0AfH26P-DjwDw8Yknf4"
  },
  "error_code": "0",
  "error_msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
