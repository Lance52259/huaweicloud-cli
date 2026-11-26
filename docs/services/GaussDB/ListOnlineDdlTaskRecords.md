# ListOnlineDdlTaskRecords

查询无锁变更任务记录列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/operation-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --end_time
    optional    string    query    **参数解释**：
    
    查询的结束时间戳，格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区，
    传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由数字组成，长度为13个字符。
    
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
    
    ≥0。
    
    **默认取值**：
    
    0。
  --start_time
    optional    string    query    **参数解释**：
    
    查询的起始时间戳，格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区，
    传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由数字组成，长度为13个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListOnlineDdlTaskRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "alter_stage": 3,
      "created_at": 1743563656172,
      "ended_at": 1743563683552,
      "error_reason": "XXX",
      "percentage": 100,
      "task_content": [
        {
          "ddl_info": [
            {
              "sql": "Alter table test_tb add name varchar(11)",
              "table": "test_tb"
            }
          ],
          "schema": "testdb"
        }
      ],
      "task_id": "42371a73-a6ec-43e4-89d6-540f492f7e7b",
      "task_status": "alter successful",
      "temp_table_name": "~test_tb_20250402111436_del"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
