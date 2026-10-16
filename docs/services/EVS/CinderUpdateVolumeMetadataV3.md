# CinderUpdateVolumeMetadataV3

更新云硬盘的元数据。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/volumes/{{volume_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --metadata.{*}
    required    string    body    需要更新的元数据信息，请参见•[metadata参数说明](https://support.huaweicloud.com/api-evs/evs_04_3040.html#evs_04_3040__evs_04_2076_li54973602211845)。
    
    metadata中的key和value长度不大于255个字节。
```

## 请求示例

```bash
hcloud EVS CinderUpdateVolumeMetadataV3 --cli-profile=profileName --project_id=value --volume_id=value --metadata.{*}=value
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
