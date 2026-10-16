# ListAuditLogs

获取审计日志列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/audit-logs`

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
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    string    query    **参数解释**：
    
    查询结束时间。
    
    **约束限制**：
    格式为“yyyy-mm-ddThh:mm:ssZ”， 大于查询开始时间，时间跨度不超过30天，
    
    其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    required    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100
    
    **默认取值**：
    
    10
  --offset
    required    integer    query    **参数解释**：  
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    ≥0
    
    **默认取值**： 
    
    0
  --start_time
    required    string    query    **参数解释**：
    
    查询开始时间。
    
    **约束限制**：
    
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ListAuditLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListAuditLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDB ListAuditLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  audit_logs.[N].id
    string    **参数解释**：
    
    审计日志ID。
    
    **取值范围**：
    
    不涉及。
  audit_logs.[N].name
    string    **参数解释**：
    
    审计日志文件名。
    
    **取值范围**：
    
    不涉及。
  audit_logs.[N].size
    integer    **参数解释**：
    
    审计日志大小，单位：KB。
    
    **取值范围**：
    
    不涉及。
  audit_logs.[N].begin_time
    string    **参数解释**：
    
    审计日志开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
  audit_logs.[N].end_time
    string    **参数解释**：
    
    审计日志结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
  total_count
    integer    **参数解释**：
    
    总记录数。
    
    **取值范围**：
    
    不小于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_logs": [
    {
      "begin_time": "2019-11-06T09:03:34+0800",
      "end_time": "2019-11-06T10:39:15+0800",
      "id": "fa163ea0e2bet11e9d832166a2cf894c5br01",
      "name": "317156_20190916032844_eb8fe5d181ec44a2850302691541f760in01_Audit_166a2cf8-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    },
    {
      "begin_time": "2019-11-07T09:04:35+0800",
      "end_time": "2019-11-07T10:38:16+0800",
      "id": "fa163ea0e2bet11e9d832136a668094c5br01",
      "name": "317162_20190916032838_eb8fe5d181ec44a2850302691541f760in01_Audit_136a6680-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
