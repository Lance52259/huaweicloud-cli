# ListPipes

获取管道列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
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
  --pipe_id_in_query
    optional    string    query    管道ID
  --pipe_name_in_query
    optional    string    query    管道名称
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
```

## 请求示例

1. 执行 `hcloud SecMaster ListPipes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPipes/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "pipe_id_in_query": "value",
    "pipe_name_in_query": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListPipes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].project_id
    string    项目ID
  records.[N].workspace_id
    string    UUID
  records.[N].pipe_id
    string    UUID
  records.[N].pipe_name
    string    管道名称
  records.[N].pipe_alias
    string    管道别名
  records.[N].category
    string    **参数解释**:
    管道目录
    - STREAMING_TO_INDEX 流式写入索引
    - STREAMING_TO_LAKE 流式写入数据湖
    - STREAMING_TO_INDEX_LAKE 流式写入索引和数据湖
    - STREAMING  流式传输中
    
    **约束限制**
    不涉及 
    **取值范围**:
    - STREAMING_TO_INDEX
    - STREAMING_TO_LAKE
    - STREAMING_TO_INDEX_LAKE
    - STREAMING
    
    **默认值**
    不涉及
  records.[N].directory
    string    directory 目录分组
  records.[N].description
    string    管道描述
  records.[N].process_status
    string    **参数解释**:
    作业处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - DELETING 删除中
    - UPDATING_FAILED 更新失败
    - DELETING_FAILED 删除失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - UPDATING_FAILED
    - DELETING_FAILED
    
    **默认值**
    不涉及
  records.[N].process_error
    string    **参数解释**:
    管道处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  records.[N].owner_type
    string    **参数解释**:
    管道所有者类型
    - SYSTEM 系统
    - USER 用户
    - CLOUD_LOG 云日志
    
    **约束限制**
    不涉及
    **取值范围**:
    - SYSTEM
    - USER
    - CLOUD_LOG
    
    **默认值**
    不涉及
  records.[N].create_time
    integer    毫秒时间戳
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
      "category": "STREAMING_TO_INDEX",
      "create_time": 1754998254580,
      "delete_time": 0,
      "description": "test123",
      "directory": "",
      "owner_type": "USER",
      "pipe_alias": "test",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "pipe_name": "cp1_0812",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_time": 1768383768886,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
