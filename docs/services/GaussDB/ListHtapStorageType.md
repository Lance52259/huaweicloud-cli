# ListHtapStorageType

获取HTAP实例存储类型。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/htap/storage-type/{{database}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --database
    required    string    path    HTAP数据库名。
    取值范围：
    - star-rocks
    - click-house
  --version_name
    required    string    query    数据库大版本号
```

## 请求示例

```bash
hcloud GaussDB ListHtapStorageType --cli-profile=profileName --project_id=value --database=value --version_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_type.[N].name
    string    存储介质名。
  storage_type.[N].az_status.{*}
    string    可支持可用区信息。
  storage_type.[N].min_volume_size
    integer    最小可提供磁盘大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "storage_type": [
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "min_volume_size": 50,
      "name": "ULTRAHIGH"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "unsupported",
        "cn-southwest-244d": "unsupported"
      },
      "min_volume_size": 40,
      "name": "ESSD"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
