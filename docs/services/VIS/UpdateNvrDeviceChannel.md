# UpdateNvrDeviceChannel

该接口用于更新NVR设备的通道列表。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/devices/{{device_id}}/channel-refresh`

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
  --device_id
    required    string    path    设备ID
```

## 请求示例

```bash
hcloud VIS UpdateNvrDeviceChannel --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "VIS.0302",
  "error_msg": "Failed to find the device."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
