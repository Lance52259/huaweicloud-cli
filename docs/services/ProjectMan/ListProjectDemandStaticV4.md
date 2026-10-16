# ListProjectDemandStaticV4

获取需求统计信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/demand-statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ProjectMan ListProjectDemandStaticV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  demand_statistics.[N].closed_num
    integer    已关闭数量
  demand_statistics.[N].module
    string    模块
  demand_statistics.[N].new_num
    integer    新建的数量
  demand_statistics.[N].process_num
    integer    开发中的数量
  demand_statistics.[N].rejected_num
    integer    已拒绝数量
  demand_statistics.[N].solved_num
    integer    已解决数量
  demand_statistics.[N].test_num
    integer    测试中的数量
  demand_statistics.[N].total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"demand_statistics\": [\n    {\n      \"closed_num\": 1,\n      \"module\": \"计费\",\n      \"new_num\": 1,\n      \"process_num\": 1,\n      \"rejected_num\": 1,\n      \"solved_num\": 1,\n      \"test_num\": 1,\n      \"total\": 1\n    }\n  ]\n}"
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
