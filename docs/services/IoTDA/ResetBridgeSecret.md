# ResetBridgeSecret

应用服务器可调用此接口在物联网平台上重置网桥密钥。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/bridges/{{bridge_id}}/reset-secret`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --bridge_id
    required    string    path    网桥ID。**取值范围**：长度不超过36，只允许字母、数字、_-字符的组合。
  --force_disconnect
    optional    boolean    body    是否强制断开网桥的连接，当前仅限长连接。
```

## 请求示例

1. 执行 `hcloud IoTDA ResetBridgeSecret --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ResetBridgeSecret --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "force_disconnect": true
  },
  "path": {
    "bridge_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ResetBridgeSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bridge_id
    string    网桥ID
  secret
    string    网桥密钥。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "secret": "3b935a250c50dc2c6d481d048cefdc3c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
