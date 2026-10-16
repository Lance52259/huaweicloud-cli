# UpdatePipeSchema

更新管道结构

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/schema`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipe_id
    required    string    path    管道ID
  --workspace_id
    required    string    path    工作空间ID
  --columns.[N].column_data_type
    required    string    body    **参数解释**:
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
  --columns.[N].column_name
    required    string    body    表列名称
  --time_filter
    required    string    body    管道过滤列
  --columns.[N].array
    optional    boolean    body    是否为数组
  --columns.[N].column_data_type_setting
    optional    string    body    列数据类型设置
  --columns.[N].column_type
    optional    string    body    **参数解释**:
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
  --columns.[N].column_type_setting
    optional    string    body    列类型设置
  --columns.[N].default_value
    optional    string    body    列默认值
  --columns.[N].depth
    optional    integer    body    列深度
  --columns.[N].nullable
    optional    boolean    body    列是否可为空
  --columns.[N].own_name
    optional    string    body    列名称
  --columns.[N].parent_name
    optional    string    body    列名称
  --watermark_column
    optional    string    body    管道水线列
  --watermark_interval
    optional    number    body    管道水线间隔时长
```

## 请求示例

1. 执行 `hcloud SecMaster UpdatePipeSchema/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePipeSchema/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "columns": [
      {
        "array": true,
        "column_data_type": "value",
        "column_data_type_setting": "value",
        "column_name": "value",
        "column_type": "value",
        "column_type_setting": "value",
        "default_value": "value",
        "depth": 1,
        "nullable": true,
        "own_name": "value",
        "parent_name": "value"
      }
    ],
    "time_filter": "value",
    "watermark_column": "value",
    "watermark_interval": 1
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdatePipeSchema/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  columns.[N].column_name
    string    表列名称
  columns.[N].column_data_type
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
  columns.[N].column_data_type_setting
    string    列数据类型设置
  columns.[N].column_type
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
  columns.[N].column_type_setting
    string    列类型设置
  columns.[N].default_value
    string    列默认值
  columns.[N].nullable
    boolean    列是否可为空
  columns.[N].array
    boolean    是否为数组
  columns.[N].depth
    integer    列深度
  columns.[N].parent_name
    string    列名称
  columns.[N].own_name
    string    列名称
  watermark_column
    string    管道水线列
  watermark_interval
    number    管道水线间隔时长
  time_filter
    string    管道过滤列
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
