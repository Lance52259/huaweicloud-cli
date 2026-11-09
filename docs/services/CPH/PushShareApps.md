# PushShareApps

推送应用tar文件至共享应用存储目录中，该功能仅在支持共享应用的云手机服务器上可实现。[接口调用前请先确保已完成CPH服务操作OBS桶的委托授权。委托CPH操作OBS桶请参见[委托CPH操作OBS桶](https://support.huaweicloud.com/bestpractice-cph/cph_bp_0050.html)。](tag:hws)

注意：不能向存在低安卓版本云手机的服务器推送高安卓版本手机导出的应用包，否则可能会造成手机数据兼容性问题。如果您使用的是physical.kg1.4xlarge.a.cp服务器规格，请确保共享存储的可用空间大于两倍的tar包大小

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/share-apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bucket_name
    required    string    body    合法的OBS桶名，3-63个字符，只能由小写字母、数字、中划线（-）和小数点组成
  --object_path
    required    string    body    合法的OBS对象key，最大长度1024字符。仅支持大小写字母、数字、小数点（.）、斜线（/）、中划线（-）、下划线（_）、加号（+）、井号（#）、等号等这些字符。
    推送的文件只支持tar文件类型。推送时，按tar文件解压后的文件目录结构推送到手机。
  --package_name
    required    string    body    合法的应用包名。
  --server_ids.[N]
    required    array<string>    body    云手机服务器ID列表。传入的服务器id个数范围为[1, 20]。
  --pre_install_app
    optional    integer    body    是否预装应用。
    - 1：预装
    - 0：不预装；默认不预装
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPH PushShareApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH PushShareApps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "bucket",
    "object_path": "my_apps/test.tar",
    "package_name": "com.miniteck.miniworld",
    "pre_install_app": 0,
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPH PushShareApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "server_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "server_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
