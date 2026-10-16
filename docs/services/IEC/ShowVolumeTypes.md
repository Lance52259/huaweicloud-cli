# ShowVolumeTypes

查询硬盘类型列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudvolumes/volume-types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IEC ShowVolumeTypes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume_types.[N].id
    string    硬盘类型的ID。
  volume_types.[N].name
    string    硬盘类型名称。
  volume_types.[N].status
    string    磁盘类型的状态：
    取值范围：normal(当前磁盘类型存在未售罄站点)，sellout(当前磁盘类型所有站点均售罄)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume_types": [
    {
      "id": "a1d587f9-ceb2-4261-a04a-b5d217239a8d",
      "name": "SATA",
      "status": "normal"
    },
    {
      "id": "1c3b6c4e-b0a8-4452-9e6a-e97dbdc569ea",
      "name": "SAS",
      "status": "sellout"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
