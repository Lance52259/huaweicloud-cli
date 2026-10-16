# InstallApp

调用此接口可以向云机实例批量安装app。
接口返回当前安装任务的task_id，此task_id有固定前缀“ZGCA”。
用户根据返回的task_id，调用GetTask实例执行任务查询接口去查询执行结果。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/app/install`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud KooPhone InstallApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone InstallApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "biz_type": "value",
    "content_md5": "value",
    "content_type": "value",
    "fast_install": "value",
    "file_name": "value",
    "install_package_url": "value",
    "instance_id_list": [
      {}
    ],
    "object_name": "value",
    "object_size": "value",
    "object_version": "value"
  }
}
```

```bash
hcloud KooPhone InstallApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
