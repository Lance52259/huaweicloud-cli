# ListWdrSnapshotAvailableGroups

查询实例WDR可用快照分组列表，剔除发生内核重置（节点重启、主备倒换、性能指标进行RESET操作、DROP DATABASE）的时间区间。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots/available-groups`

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
  --begin_time
    required    string    query    **参数解释**:
    开始时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    格式为“yyyy-mm-ddThh:mm:ssZ”。注意，对于时区的+号，需要进行编码，替换为%2B。
    **默认取值**:
    不涉及。
  --end_time
    required    string    query    **参数解释**:
    结束时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    格式为“yyyy-mm-ddThh:mm:ssZ”。对于时区的+号，需要进行编码，替换为%2B。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    分组数量。
    **取值范围**:
    不涉及。
  groups.[N].total_count
    integer    **参数解释**:
    快照总记录数。
    **取值范围**:
    不涉及。
  groups.[N].begin_time
    integer    **参数解释**:
    分组开始时间。对应该分组下的第一个快照的开始时间。
    **取值范围**:
    不涉及。
  groups.[N].end_time
    integer    **参数解释**:
    分组结束时间。对应该分组下的最后一个快照的结束时间。
    **取值范围**:
    不涉及。
  groups.[N].snapshots.[N].id
    string    **参数解释**:
    快照ID。
    **取值范围**:
    不涉及。
  groups.[N].snapshots.[N].start_time
    integer    **参数解释**:
    快照开始时间。
    **取值范围**:
    不涉及。
  groups.[N].snapshots.[N].end_time
    integer    **参数解释**:
    快照结束时间。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "begin_time": 1735704123000,
      "end_time": 1735709403000,
      "snapshots": [
        {
          "end_time": 1735704603000,
          "id": "1",
          "start_time": 1735704123000
        },
        {
          "end_time": 1735709403000,
          "id": "2",
          "start_time": 1735708203000
        }
      ],
      "total_count": 2
    },
    {
      "begin_time": 1735713003000,
      "end_time": 1735718103000,
      "snapshots": [
        {
          "end_time": 1735713183000,
          "id": "3",
          "start_time": 1735713003000
        },
        {
          "end_time": 1735717203000,
          "id": "4",
          "start_time": 1735716783000
        },
        {
          "end_time": 1735718103000,
          "id": "5",
          "start_time": 1735717803000
        }
      ],
      "total_count": 3
    }
  ],
  "total_coutn": 2
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.00114000",
  "error_msg": "系统内部错误。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
