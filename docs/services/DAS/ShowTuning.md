# ShowTuning

获取诊断结果

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/tuning/{{message_id}}/show-tuning-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --connection_id
    required    string    path    连接Id
  --message_id
    required    string    path    诊断messageId
```

## 请求示例

```bash
hcloud DAS ShowTuning --cli-profile=profileName --project_id=value --connection_id=value --message_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tune_result.message_id
    string    messageId
  tune_result.status_code
    string    状态码
  tune_result.error_code
    string    错误码
  tune_result.error_message
    string    错误信息
  tune_result.index_advice.[N].schema_name
    string    schema名
  tune_result.index_advice.[N].table_name
    string    表名
  tune_result.index_advice.[N].index_name
    string    索引名
  tune_result.index_advice.[N].columns.[N]
    array<string>    列
  tune_result.index_advice.[N].unique
    boolean    是否唯一
  tune_result.index_advice.[N].track_id
    string    追踪id
  tune_result.index_advice.[N].quality
    object    质量
  tune_result.index_advice.[N].ddl_add_index
    string    ddl需要添加的索引
  tune_result.tuning_advice.[N]
    array<string>    诊断建议
  tune_result.formatted_sql
    string    格式化SQL
  tune_result.original_sql
    string    原始SQL
  tune_result.explain.[N].id
    integer    select子句的编号
  tune_result.explain.[N].select_type
    string    select子句的类型
  tune_result.explain.[N].table
    string    SQL优化器选择的表join顺序。
  tune_result.explain.[N].type
    string    查找表中行的访问类型(从好到坏依次为：null>system>const>eq_ref>ref>range>index>all)。
  tune_result.explain.[N].possible_keys
    string    有助于高效查找行的索引。
  tune_result.explain.[N].key
    string    出于最小化查询成本考虑，SQL优化器实际使用的索引
  tune_result.explain.[N].key_len
    string    key列所示索引的长度（字节）
  tune_result.explain.[N].ref
    string    在使用key列所示索引查找数据时用到的列或常量
  tune_result.explain.[N].rows
    integer    key列所示索引的长度（字节）
  tune_result.explain.[N].filtered
    number    sql解析的额外信息：当出现using index时，说明SQL使用覆盖索引，性能较好；而当出现 using filesort、using temporary、using where时，说明查询需要优化。
  tune_result.explain.[N].extra
    string    sql解析的额外信息：当出现using index时，说明SQL使用覆盖索引，性能较好；而当出现 using filesort、using temporary、using where时，说明查询需要优化。
  tune_result.tb_pos_infos.[N].schema_name
    string    Schema名称
  tune_result.tb_pos_infos.[N].origin_name
    string    原始名称
  tune_result.tb_pos_infos.[N].name
    string    名称
  tune_result.tb_pos_infos.[N].start
    integer    开始
  tune_result.tb_pos_infos.[N].end
    integer    结束
  tune_result.feedback_infos.id
    string    编号
  tune_result.feedback_infos.project_id
    string    项目Id
  tune_result.feedback_infos.message_id
    string    任务消息唯一Id
  tune_result.feedback_infos.feedback_grade
    string    反馈等级
  tune_result.feedback_infos.feedback_content
    string    反馈内容
  tune_result.feedback_infos.gmt_created
    integer    创建时间
  tune_result.feedback_infos.gmt_modified
    integer    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tune_result": {
    "error_code": "string",
    "error_message": "string",
    "explain": [
      {
        "extra": "string",
        "filtered": 0,
        "id": 0,
        "key": "string",
        "key_len": "string",
        "possible_keys": "string",
        "ref": "string",
        "rows": 0,
        "select_type": "string",
        "table": "string",
        "type": "string"
      }
    ],
    "feedback_infos": {
      "feedback_content": "string",
      "feedback_grade": "string",
      "gmt_created": 0,
      "gmt_modified": 0,
      "id": "string",
      "message_id": "string",
      "project_id": "string"
    },
    "formatted_sql": "string",
    "index_advice": [
      {
        "columns": [
          "string"
        ],
        "ddl_add_index": "string",
        "index_name": "string",
        "quality": {},
        "schema_name": "string",
        "table_name": "string",
        "track_id": "string",
        "unique": true
      }
    ],
    "message_id": "string",
    "original_sql": "string",
    "status_code": "string",
    "tb_pos_infos": [
      {
        "end": 0,
        "name": "string",
        "origin_name": "string",
        "schema_name": "string",
        "start": 0
      }
    ],
    "tuning_advice": [
      "string"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
