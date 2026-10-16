# CinderAddVolumeMetadataV3

添加云硬盘的元数据。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/volumes/{{volume_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
  --metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段。
    0代表不加密。
    1代表加密。
    该字段不存在时，云硬盘默认为不加密
  --metadata.full_clone
    optional    string    body    从快照创建云硬盘时，字段的值为0表示使用link克隆方式
  --metadata.hw:passthrough
    optional    string    body    metadata中的表示云硬盘设备类型的字段。
    true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    false表示云硬盘的设备类型为VBD类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    该字段不存在时，云硬盘默认为VBD类型
```

## 请求示例

1. 执行 `hcloud EVS CinderAddVolumeMetadataV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderAddVolumeMetadataV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata": {
      "__system__cmkid": "value",
      "__system__encrypted": "value",
      "full_clone": "value",
      "hw:passthrough": "value"
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS CinderAddVolumeMetadataV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.{*}
    string    键值对，云硬盘快照的元数据信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "key1": "value1",
    "key2": "value2"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
