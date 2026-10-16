# ListOrder

客户查询服务单列表

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`GET /v1/orders/list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --applicant
    optional    string    query    申请人
  --end_time
    optional    string    query    时间范围-结束
  --key_word
    optional    string    query    关键字
  --limit
    optional    integer    query    单页大小
  --offset
    optional    integer    query    横移量
  --sort_dir
    optional    string    query    排序方式
  --sort_key
    optional    string    query    排序字段
  --stage
    optional    string    query    阶段
  --start_time
    optional    string    query    时间范围-开始
  --status
    optional    string    query    状态
  --sub_type
    optional    string    query    服务条目
  --type
    optional    string    query    服务类型
```

## 请求示例

1. 执行 `hcloud DCOS ListOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS ListOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "applicant": "value",
    "end_time": "value",
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "stage": "value",
    "start_time": "value",
    "status": "value",
    "sub_type": "value",
    "type": "value"
  }
}
```

```bash
hcloud DCOS ListOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pagination.total
    integer    总数
  pagination.offset
    integer    偏移量
  pagination.limit
    integer    每页显示的条目
  data.[N].number
    string    服务单号
  data.[N].title
    string    标题
  data.[N].type
    string    服务单类型:IDC运维 设备运维 设备检查 客户陪同
  data.[N].sub_type
    string    具体操作类型:设备物理上下电
  data.[N].model_code
    string    服务单类型编码
  data.[N].room_code
    string    机房编码
  data.[N].room_name
    string    机房编码
  data.[N].dc_name
    string    机房编码
  data.[N].stage
    string    当前阶段.DRAFT草稿、SUMMITED服务申请、IN_PROGRESS服务处理中、ACCEPTANCE服务验收、CLOSED服务关闭
  data.[N].status
    string    当前状态
  data.[N].applicant
    string    申请人
  data.[N].create_time
    string    申请时间/创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
