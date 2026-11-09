# ExportSlowSql

导出表信息

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/table-volume/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --database_name
    required    string    body    **参数解释**:
    数据库名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --schema_names.[N]
    required    array<string>    body    **参数解释**:
    schema名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sort_key
    optional    string    body    **参数解释**:
    排序字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    - table_size：表的大小。
    - id：表ID。
    - table_name：表名称。
    - table_owner：表所属用户名称。
    - database_name：数据库名称。
    - schema_name：schema名称。
    - is_part_type：表或者索引是否具有分区表的性质。
    - is_hash_cluster_key：是否包含hash分区列信息。
    - tuples：表中行的数目。
    - create_time：创建时间。
    - update_time：修改时间。
    - average_size：表大小平均值(totalsize/DN个数，该值为平均分布的理想情况下，表在各DN占用空间大小)。
    - max_ratio：单DN表大小最大值占比（表在各DN占用空间的最大值/totalsize）。
    - min_ratio：单DN表大小最小值占比（表在各DN占用空间的最小值/totalsize）。
    - skew_size：表分布倾斜值（单DN表大小最大值 - 单DN表大小最小值）。
    - skew_ratio：表分布倾斜率（skewsize/totalsize）。
    - skew_stddev：表分布标准方差（在表大小一定的情况下，该值越大表明表的整体分布情况越倾斜）。
    
    **默认取值**
    不涉及。
  --sort_order
    optional    string    body    **参数解释**
    实时会话统计排序方式。
    **约束限制**:
    不涉及。
    **取值范围**
    - ASC：根据sort_key值升序。
    - DESC：根据sort_key值降序。
    
    **默认取值**
    ASC
  --table_name
    optional    string    body    **参数解释**:
    表名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --user_name
    optional    string    body    **参数解释**:
    表所属用户名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ExportSlowSql --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ExportSlowSql --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_name": "string",
    "schema_names": [
      {}
    ],
    "sort_key": "table_size",
    "sort_order": "ASC",
    "table_name": "string",
    "user_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ExportSlowSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
