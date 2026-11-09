# ShowBugDensityV2

查询缺陷密度

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/{{project_id}}/bug-density/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --date_range
    optional    string    body    统计周期
  --dividend.custom_fields.[N].name
    optional    string    body    自定义字段名称
  --dividend.custom_fields.[N].options
    optional    string    body    自定义字段取值，逗号分隔
  --divisor
    optional    object    body    指标分母过滤条件
  --metric_type
    optional    string    body    指标类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ShowBugDensityV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ShowBugDensityV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "date_range": "1590940800000,1593446400000",
    "dividend": {
      "custom_fields": [
        {
          "name": "问题类型",
          "options": "线上问题,测试问题"
        }
      ]
    },
    "divisor": {},
    "metric_type": "bug_density"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ShowBugDensityV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dividend_value
    string    指标分子数值
  divisor_value
    string    指标分母数值
  metric_name
    string    指标名称
  metric_value
    string    指标数值
  project_id
    string    项目ID
  project_name
    string    项目名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"dividend_value\": 15,\n  \"divisor_value\": 20,\n  \"metric_name\": \"completion_rate|bug_density|bugs_per_developer\",\n  \"metric_value\": 0.8945,\n  \"project_id\": \"eace9c0a00574de6878ab580daa9a317\",\n  \"project_name\": \"demo\"\n}"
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
