# CreateDeviceChannel

此接口用于创建GB/T28181设备（摄像头、网络硬盘录像机等）通道。创建成功之后，自动为GB/T28181设备生成设备ID，以及选择关联的GB/T28181凭证。用户在设备注册时使用该设备ID与凭证，作为设备的用户名以及认证ID址。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/devices`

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
  --type
    required    string    body    设备类型，目前仅支持IPC和NVR类型的设备，不区分大小写。
  --username
    required    string    body    关联的GB/T28181设备密码对应的用户名。
  --auto_invite
    optional    boolean    body    是否开启自动邀约，取值范围如下。
    - true：表示开启自动邀约，设备注册上线后，自动发起视频邀约。
    - false：表示不开启自动邀约。当type字段为IPC时生效。
    
    默认值为false。
  --description
    optional    string    body    设备的描述，可填字符串最大长度为500。
  --quantity
    optional    integer    body    创建设备的个数。最小值为1，最大值为用户当前可以创建设备的剩余配额，不填该参数时默认值为1。
  --suffix
    optional    string    body    设备通道关联的视频流名称后缀。国标设备注册后，会自动创建该设备关联的视频流，视频流的名称可以添加suffix字段作为名称后缀以帮助用户更好区分不同的视频流。后缀长度为0位到30位之间（长度为0时表示不设置后缀），可以包含字母、数字、中划线（-）或者下划线（_），不能包含其他的特殊字符。
```

## 请求示例

1. 执行 `hcloud VIS CreateDeviceChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS CreateDeviceChannel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_invite": true,
    "description": "value",
    "quantity": 1,
    "suffix": "value",
    "type": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VIS CreateDeviceChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id_list.[N]
    array<string>    创建成功的设备ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_id_list": [
    "34020000001300******",
    "34020000001300******"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0102",
  "error_msg": "The username of GB28181 password is not found."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
