# ShowBackupRetainPolicy

查询备份保留策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backup-retain-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --limit
    required    integer    body    **参数解释**
    
    查询记录数。
    
    **约束限制**
    
    不能为负数。
    
    **取值范围**
    
    最小值为1，最大值为100。
    
    **默认取值**
    
    10
  --offset
    required    integer    body    **参数解释**
    
    索引位置，偏移量。
    
    **约束限制**
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    **取值范围**
    
    大于等于0的整数。
    
    **默认取值**
    
    0
  --begin_time
    optional    string    body    **参数解释**
    
    查询开始时间。时间指实例的删除时间。
    
    **约束限制**
    
    “begin_time”有值时，“end_time”必选。
    “begin_time”有值时，查询实例状态为已删除的实例。
    
    **取值范围**
    
    格式为“yyyy-mm-ddThh:mm:ss±HH:mm”。
    
    其中，T指某个时间的开始；±HH:mm指时区偏移量，例如北京时间偏移显示为+08:00。
    
    **默认取值**
    
    不涉及。
  --end_time
    optional    string    body    **参数解释**
    
    查询结束时间。时间指实例的删除时间
    
    **约束限制**
    
    “end_time”有值时，“begin_time”必选。
    “end_time”有值时，查询实例状态为已删除的实例。
    
    **取值范围**
    
    格式为“yyyy-mm-ddThh:mm:ss±HH:mm”，且大于查询开始时间。
    
    其中，T指某个时间的开始；±HH:mm指时区偏移量，例如北京时间偏移显示为+08:00。
    
    **默认取值**
    
    不涉及。
  --instance_status
    optional    string    body    **参数解释**：
    
    实例状态
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    normal、deleted
    
    **默认取值**：
    
    不涉及。
  --instanceids.[N]
    optional    array<string>    body    **参数解释**：
    
    实例ID列表，实例ID是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    实例ID只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud RDS ShowBackupRetainPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ShowBackupRetainPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_time": "value",
    "end_time": "value",
    "instance_status": "value",
    "instanceids": [
      {}
    ],
    "limit": 1,
    "offset": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ShowBackupRetainPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"total\":1,\n    \"data\":[{\n            \"instance_id\": \"00005820868e49ceb127d1b381575b69in01\",\n            \"name\": \"AUTO-80-HA-CLOUDSSD\",\n            \"engine_version\": \"8.0.32.240100\",\n            \"engine_name\": \"mysql\",\n            \"instance_delete_time\": 1713355201652,\n            \"auto\": \"NONE\",\n            \"manual\": \"ALL\"\n        },\n    ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
