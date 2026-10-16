# CreatePipe

创建数据管道

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --dataspace_id
    required    string    body    工作空间ID
  --pipe_name
    required    string    body    数据管道名称；必须以英文字母开头，且只能包含小写英文字母、数字和'_'，且'_'不能在结尾，也不能连续出现。 不能以系统预留的前缀isap_、csb_、secmaster_、sec_、s_sec_、i_sec_、l_sec_、security_开头
  --shards
    required    integer    body    数据管道分区个数；默认创建1个，最大支持创建64个分区
  --storage_period
    required    integer    body    数据的保存时间，单位为天；默认30天，取值范围为7~180. 配置180天需提工单申请
  --description
    optional    string    body    描述
  --mapping.{*}.is_chinese_exist
    optional    boolean    body    是否包含中文
  --mapping.{*}.type
    optional    string    body    **参数解释**:
    字段类型
    - text 全文索引字段
    - keyword 关键字类型，适用于精确匹配
    - long 长整型
    - integer 整型
    - double 双精度浮点数
    - float 单精度浮点数
    - date 日期类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - text
    - keyword
    - long
    - integer
    - double
    - float
    - date
    
    **默认值**
    不涉及
  --timestamp_field
    optional    string    body    时间戳字段
```

## 请求示例

1. 执行 `hcloud SecMaster CreatePipe/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreatePipe/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataspace_id": "value",
    "description": "value",
    "mapping": {
      "{*}": {
        "is_chinese_exist": true,
        "type": "value"
      }
    },
    "pipe_name": "value",
    "shards": 1,
    "storage_period": 1,
    "timestamp_field": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreatePipe/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_by
    string    创建者
  create_time
    integer    创建时间
  dataspace_id
    string    数据空间id
  dataspace_name
    string    数据空间名称
  description
    string    描述信息
  domain_id
    string    用户domainId
  pipe_id
    string    管道ID
  pipe_name
    string    管道名称
  pipe_type
    string    管道类型(system-defined，系统预定义)、1(user-defined，用户自定义)
  project_id
    string    项目id
  shards
    integer    索引分片数量
  storage_period
    integer    索引存储天数
  update_by
    string    更新者
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "create_time": 1584883694354,
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "dataspace-01",
  "description": "test pipe",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "pipe_name": "pipe-01",
  "pipe_type": "system-defined",
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "shards": 3,
  "storage_period": 30,
  "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "update_time": 1584883694354
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.00000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.00000012",
  "error_msg": "Permission denied!"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SecMaster.00000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.00000008",
  "error_msg": "System inner error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
