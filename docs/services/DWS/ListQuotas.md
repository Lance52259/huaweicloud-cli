# ListQuotas

查询单租户在DWS服务下的配额信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/quotas`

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
hcloud DWS ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    **参数解释**：
    项目资源类型。
    **取值范围**：
    - instances：实例数类型
    - core：核数类型
    - ram：内存类型
    - disk：磁盘数量类型
    - disk_capacity：磁盘容量类型
    - rds：节点类型
    - cpu：cpu类型
    - mem：内存类型
    - diskNum：磁盘数量类型
    - diskGB：磁盘大小类型
  quotas.resources.[N].used
    integer    **参数解释**：
    已使用的资源数量。
    **取值范围**：
    不涉及。
  quotas.resources.[N].quota
    integer    **参数解释**：
    项目资源配额。
    **取值范围**：
    不涉及。
  quotas.resources.[N].unit
    string    **参数解释**：
    资源计量单位。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "instances",
        "unit": "",
        "used": 3
      },
      {
        "quota": 100,
        "type": "core",
        "unit": "",
        "used": 12
      },
      {
        "quota": 1000,
        "type": "ram",
        "unit": "GB",
        "used": 24
      },
      {
        "quota": 100,
        "type": "disk",
        "unit": "",
        "used": 6
      },
      {
        "quota": 1000,
        "type": "disk_capacity",
        "unit": "GB",
        "used": 600
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
