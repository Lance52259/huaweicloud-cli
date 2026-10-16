# ListColdTableMetas

查询冷表元信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/cold-tables/meta`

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
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    10。
  --offset
    optional    integer    query    **参数解释**：  
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    ≥0
    
    **默认取值**： 
    
    0
```

## 请求示例

1. 执行 `hcloud GaussDB ListColdTableMetas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListColdTableMetas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ListColdTableMetas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    
    冷表元信息记录总数。
    
    **取值范围**：
    
    ≥0。
  meta_info.[N].space_id
    string    **参数解释**：
    
    表空间ID。
    
    **取值范围**：
    
    不涉及。
  meta_info.[N].dd_id
    string    **参数解释**：
    
    表ID。
    
    **取值范围**：
    
    不涉及。
  meta_info.[N].database_name
    string    **参数解释**：
    
    冷表库名。
    
    **取值范围**：
    
    不涉及。
  meta_info.[N].table_name
    string    **参数解释**：
    
    冷表表名。
    
    **取值范围**：
    
    不涉及。
  meta_info.[N].partition_name
    string    **参数解释**：
    
    冷表分区名。
    
    **取值范围**：
    
    不涉及。
  meta_info.[N].expiration_time
    integer    **参数解释**：
    
    冷表有效周期（秒）。
    
    **取值范围**：
    
    ≥0。
  meta_info.[N].retained_time
    integer    **参数解释**：
    
    冷表已保留时间（秒）。
    
    **取值范围**：
    
    ≥0。
  meta_info.[N].data_size
    number    **参数解释**：
    
    冷表数据量大小（MB）。
    
    **取值范围**：
    
    ≥0。
  total_data_size
    number    **参数解释**：
    
    冷表数据量总大小（MB）。
    
    **取值范围**：
    
    ≥0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": [
    {
      "data_size": 1,
      "database_name": "test_db",
      "dd_id": "100",
      "expiration_time": 691200,
      "partition_name": "p1",
      "retained_time": 0,
      "space_id": "20",
      "table_name": "test_table"
    }
  ],
  "total": 1,
  "total_data_size": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
