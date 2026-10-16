# ShowShardDiskMessages

获取分片的磁盘使用信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/shard-volume-usage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowShardDiskMessages --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_disk_infos.[N].group_id
    string    **参数解释**：
    分片组ID。
    **取值范围**：
    不涉及。
  group_disk_infos.[N].name
    string    **参数解释**：
    分片名称。
    **取值范围**：
    不涉及。
  group_disk_infos.[N].used
    number    **参数解释**：
    分片磁盘使用率。
    **取值范围**：
    不涉及。
  group_disk_infos.[N].total
    number    **参数解释**：
    分片磁盘大小。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_disk_infos": [
    {
      "group_id": "3254324325234dkjlwerj",
      "name": "name",
      "total": 100,
      "used": 10.2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
