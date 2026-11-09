# BatchListStructDetail

根据任务ID批量查询灾备初始化对象详情。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/{{type}}/batch-struct-detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --type
    required    string    path    数据库支持迁移对象类型
  --jobs.[N]
    required    array<string>    body    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --page_req.cur_page
    optional    integer    body    **参数解释**：
    
    当前页码，用于分页查询时指定返回第几页的数据。填0可获取全部数据项。
    
    **约束限制**：
    
    - 当per_page填0时，cur_page只能填0或1。
    - 不能超过传入jobID数量除每页任务数量的最大页。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    1
  --page_req.per_page
    optional    integer    body    **参数解释**：
    
    每页返回的记录数，用于分页查询时控制每页数据量。填0可获取全部数据项。
    
    **约束限制**：
    
    - 填0时，cur_page只能填0或1。
    
    **取值范围**：
    
    0-100。
    
    **默认取值**：
    
    5
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchListStructDetail/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchListStructDetail/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "page_req": {
      "cur_page": 0,
      "per_page": 0
    }
  },
  "path": {
    "project_id": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchListStructDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  results.[N].job_id
    string    任务ID
  results.[N].error_code
    string    错误码
  results.[N].error_message
    string    错误信息
  results.[N].struct_detail.total_record
    integer    任务总数
  results.[N].struct_detail.create_time
    string    数据生成时间
  results.[N].struct_detail.list.[N].progress
    integer    进度
  results.[N].struct_detail.list.[N].src_DB
    string    源数据库名称
  results.[N].struct_detail.list.[N].src_TB
    string    源对象名称
  results.[N].struct_detail.list.[N].dst_DB
    string    目标数据库名称
  results.[N].struct_detail.list.[N].dst_TB
    string    目标对象名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "struct_detail": {
        "create_time": "1608429484785",
        "list": [
          {
            "dst_DB": "test1",
            "dst_TB": "test1",
            "progress": 100,
            "src_DB": "test1",
            "src_TB": "test1"
          }
        ],
        "total_record": 1
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
