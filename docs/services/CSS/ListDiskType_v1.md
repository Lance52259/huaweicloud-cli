# ListDiskType

获取各可用区支持的磁盘类型。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/disktypes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CSS ListDiskType/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diskTypes.[N].availabilityZone
    string    **参数解释**：
    可用区。
    **取值范围**：
    不涉及
  diskTypes.[N].volumeNames.[N]
    array<string>    **参数解释**：
    磁盘类型。
    **取值范围**：
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - ESSD：极速型SSD
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diskTypes": [
    {
      "availabilityZone": "cn-north-1a",
      "volumeNames": [
        "SATA"
      ]
    },
    {
      "availabilityZone": "cn-north-1b",
      "volumeNames": [
        "SATA",
        "SAS"
      ]
    },
    {
      "availabilityZone": "cn-north-1c",
      "volumeNames": [
        "SATA",
        "SAS",
        "SSD"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
