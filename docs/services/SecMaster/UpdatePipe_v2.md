# UpdatePipe

更新管道

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipe_id
    required    string    path    管道ID
  --workspace_id
    required    string    path    工作空间ID
  --category
    optional    string    body    **参数解释**:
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
  --description
    optional    string    body    管道描述
  --directory
    optional    string    body    directory 目录分组
  --pipe_alias
    optional    string    body    管道别名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdatePipe/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePipe/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "STREAMING_TO_INDEX",
    "description": "Pipe description",
    "directory": "主机告警规则目录分组",
    "pipe_alias": "pipe_alias"
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdatePipe/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID
  workspace_id
    string    UUID
  pipe_id
    string    UUID
  pipe_name
    string    管道名称
  pipe_alias
    string    管道别名
  category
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
  directory
    string    directory 目录分组
  description
    string    管道描述
  process_status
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
  process_error
    string    **参数解释**:
    管道处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  owner_type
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
  resources.[N].pipe_resource_type
    object    管道资源
  schema.columns.[N].column_name
    string    表列名称
  schema.columns.[N].column_data_type
    string    **参数解释**:
    列字段数据类型
    - ROW 行类型
    - MAP_STRING 字符串映射类型
    - MAP_DECIMAL 小数映射类型
    - TINYINT 微整型
    - SMALLINT 小整型
    - INT 整型
    - BIGINT 长整型
    - DECIMAL 精确小数类型
    - FLOAT 单精度浮点数
    - DOUBLE 双精度浮点数
    - CHAR 定长字符串
    - VARCHAR 不定长字符串
    - STRING 字符串类型
    - KEYWORD 关键字类型
    - BOOLEAN 布尔类型
    - DATE 日期类型
    - TIME 时间类型
    - TIMESTAMP 时间戳类型
    - TIMESTAMP_LTZ 本地时间戳类型
    
    **约束限制**
    不涉及 
    **取值范围**:
    - ROW
    - MAP_STRING
    - MAP_DECIMAL
    - TINYINT
    - SMALLINT
    - INT
    - BIGINT
    - DECIMAL
    - FLOAT
    - DOUBLE
    - CHAR
    - VARCHAR
    - STRING
    - KEYWORD
    - BOOLEAN
    - DATE
    - TIME
    - TIMESTAMP
    - TIMESTAMP_LTZ
    
    **默认值**
    不涉及
  schema.columns.[N].column_data_type_setting
    string    列数据类型设置
  schema.columns.[N].column_type
    string    **参数解释**:
    列字段类型
    - PHYSICAL 物理字段
    - METADATA 元数据字段
    - VIRTUAL_METADATA 虚拟元数据字段
    - COMPUTED 计算字段
    
    **约束限制**
    不涉及 
    **取值范围**:
    - PHYSICAL
    - METADATA
    - VIRTUAL_METADATA
    - COMPUTED
    
    **默认值**
    不涉及
  schema.columns.[N].column_type_setting
    string    列类型设置
  schema.columns.[N].default_value
    string    列默认值
  schema.columns.[N].nullable
    boolean    列是否可为空
  schema.columns.[N].array
    boolean    是否为数组
  schema.columns.[N].depth
    integer    列深度
  schema.columns.[N].parent_name
    string    列名称
  schema.columns.[N].own_name
    string    列名称
  schema.watermark_column
    string    管道水线列
  schema.watermark_interval
    number    管道水线间隔时长
  schema.time_filter
    string    管道过滤列
  create_time
    integer    毫秒时间戳
  update_time
    integer    毫秒时间戳
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "STREAMING_TO_INDEX",
  "create_time": 1754998254580,
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "owner_type": "USER",
  "pipe_alias": "test",
  "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
  "pipe_name": "cp1_0812",
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "resources": [],
  "schema": {
    "columns": [
      {
        "array": false,
        "column_data_type": "TIMESTAMP",
        "column_data_type_setting": "3",
        "column_name": "ctime",
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": true,
        "own_name": "ctime",
        "parent_name": ""
      },
      {
        "array": false,
        "column_data_type": "INT",
        "column_data_type_setting": "",
        "column_name": "age",
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": true,
        "own_name": "age",
        "parent_name": ""
      }
    ],
    "time_filter": "ctime",
    "watermark_column": "ctime",
    "watermark_interval": 5
  },
  "update_time": 1768383374003,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
