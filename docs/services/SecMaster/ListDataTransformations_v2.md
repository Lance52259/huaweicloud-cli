# ListDataTransformations

列出数据加工

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --data_transformation_id
    optional    string    query    数据转换 ID
  --data_transformation_name
    optional    string    query    数据转换名称
  --limit
    optional    integer    query    **参数解释：**
    查询数据限制
    **取值范围：**
    0-1000
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --output_table_id
    optional    string    query    输出表ID
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
```

## 请求示例

1. 执行 `hcloud SecMaster ListDataTransformations/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListDataTransformations/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "data_transformation_id": "value",
    "data_transformation_name": "value",
    "limit": 1,
    "offset": 1,
    "output_table_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListDataTransformations/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  records.[N].data_transformation_id
    string    UUID
  records.[N].data_transformation_name
    string    数据转换名称
  records.[N].script
    string    Job Script 作业脚本
  records.[N].status
    string    **参数解释**:
    作业状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  records.[N].directory
    string    directory 目录分组
  records.[N].description
    string    数据转换描述
  records.[N].job_mode
    string    **参数解释**:
    作业模式
    - STREAMING 流式处理
    - BATCH 批处理
    - SEARCH 检索
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - BATCH
    - SEARCH
    
    **默认值**
    不涉及
  records.[N].process_status
    string    **参数解释**:
    作业处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - ENABLING 启用中
    - DISABLING 停用中
    - DELETING 删除中
    - CREATE_FAILED 创建失败
    - UPDATE_FAILED 更新失败
    - ENABLE_FAILED 启用失败
    - DISABLE_FAILED 停用失败
    - DELETE_FAILED 删除失败
    - RECOVERING 恢复中
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **默认值**
    不涉及
  records.[N].process_error
    string    **参数解释**:
    数据加工处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  records.[N].environment
    string    **参数解释**:
    环境类型
    - PROD 生产环境
    - TEST 测试环境
    
    **约束限制**
    不涉及
    **取值范围**:
    - PROD
    - TEST
    
    **默认值**
    不涉及
  records.[N].output_table_id
    string    UUID
  records.[N].output_table_name
    string    表名称
  records.[N].output_table_ids.[N]
    array<string>    UUID
  records.[N].output_table_names.[N]
    array<string>    表名称
  records.[N].create_by
    string    创建者
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].update_by
    string    更新者
  records.[N].update_time
    integer    毫秒时间戳
  records.[N].delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "create_by": "31a71935020041eca4e5126652f2623e",
      "create_time": 1709610513882,
      "data_transformation_id": "d42005ca-fe1d-45e0-ac0a-cf952a942f33",
      "data_transformation_name": "job_sec_hss_log",
      "delete_time": 0,
      "description": "HSS",
      "directory": "HSS",
      "environment": "PROD",
      "job_mode": "STREAMING",
      "output_table_id": "f0679e6b-f065-4f21-a742-487797a50e7f",
      "output_table_ids": [
        "f0679e6b-f065-4f21-a742-487797a50e7f"
      ],
      "output_table_name": "i_sec_hss_log",
      "output_table_names": [
        "i_sec_hss_log"
      ],
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "script": "SELECT * FROM s_sec_hss_log",
      "status": "ENABLED",
      "update_by": "31a71935020041eca4e5126652f2623e",
      "update_time": 1768043760763
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
