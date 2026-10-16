# ListProjectIterationsV4

获取项目迭代

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/iterations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --include_deleted
    optional    boolean    query    是否包含被删除的迭代,默认false不包含被删除的迭代
  --updated_time_interval
    optional    string    query    更新迭代的时间(查询的起始时间,查询的结束时间)
```

## 请求示例

```bash
hcloud ProjectMan ListProjectIterationsV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    迭代总数
  iterations.[N].description
    string    迭代描述
  iterations.[N].end_time
    string    迭代结束时间
  iterations.[N].id
    integer    迭代id
  iterations.[N].name
    string    迭代标题
  iterations.[N].begin_time
    string    迭代开始时间
  iterations.[N].status
    string    迭代状态
  iterations.[N].updated_time
    integer    迭代更新时间，长整型时间戳
  iterations.[N].deleted
    boolean    迭代是否已经删除，false, 未删除， true已经删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 3,\n  \"iterations\": [\n    {\n      \"description\": \"description\",\n      \"end_time\": \"2019-10-17\",\n      \"id\": 9725885,\n      \"name\": \"完成html\",\n      \"begin_time\": \"2019-10-10\",\n      \"status\": \"0\",\n      \"updated_time\": 1640231944000,\n      \"deleted\": false\n    }\n  ]\n}"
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
