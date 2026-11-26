# ListColdTableTasks

查询指定实例已下发的任务列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/cold-tables/tasks`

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
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0。
    
    **默认取值**：
    
    0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListColdTableTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListColdTableTasks --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListColdTableTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "db_name": "db1",
      "partition_name": "p202301",
      "percent": 1,
      "space_id": "123",
      "status": "FINISH",
      "table_name": "orders",
      "target_storage": "OBS",
      "total_cnt": 100,
      "version": "1.0"
    },
    {
      "db_name": "db1",
      "partition_name": "",
      "percent": 0.5,
      "space_id": "456",
      "status": "RUNNING",
      "table_name": "logs",
      "target_storage": "OBS",
      "total_cnt": 200,
      "version": "1.0"
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{}
```
### 错误响应示例（HTTP 500）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
