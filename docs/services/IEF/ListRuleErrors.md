# ListRuleErrors

查询特定规则下的所有错误列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/routemgr/rules/{{rule_id}}/errors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --rule_id
    required    string    path    规则ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF ListRuleErrors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListRuleErrors --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF ListRuleErrors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足条件的错误个数
  errors.[N].detail
    string    错误详情
  errors.[N].ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  errors.[N].project_id
    string    项目ID
  errors.[N].rule_id
    string    规则ID
  errors.[N].time
    string    错误发生的时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "errors": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
