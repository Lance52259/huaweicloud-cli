# ListIrs

分页查询IR(总量/提出/接收)

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/irs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --query_type
    required    string    query    查询类型：可选ALL | DST | SRC；ALL（总量需求）查询[本空间]提给[本空间]的[根]IR + [本空间]提给[其他空间]的[根]IR + [其他空间]提给[本空间]的[根]IR + [其他空间]提给[本空间]的[子]IR；DST（归属内部）查询[本空间]提给[本空间]的[根]IR + [其他空间]提给[本空间]的[根]IR + [其他空间]提给[本空间]的[子]IR；SRC（提给外部）查询[本空间]提给[其他空间]的[根]IR
  --include_deleted
    optional    boolean    query    是否包含被删除的IR,默认false不包含被删除的IR
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
  --updated_time_interval
    optional    string    query    更新IR的时间(查询的起始时间,查询的结束时间)
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIrs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value"
  },
  "query": {
    "include_deleted": true,
    "limit": 1,
    "offset": 1,
    "query_type": "value",
    "updated_time_interval": "value"
  }
}
```

```bash
hcloud ProjectMan ListIrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  irs.[N]
    array<string>    IR返回的数组
  total
    integer    总数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
