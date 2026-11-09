# ShowCompletionRate

查询需求按时完成率

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/{{project_id}}/completion-rate/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --date_range
    optional    string    body    统计周期
  --dividend.custom_field16
    optional    string    body    自定义字段
  --dividend.custom_field17
    optional    string    body    自定义字段
  --dividend.custom_field18
    optional    string    body    自定义字段
  --dividend.custom_field19
    optional    string    body    自定义字段
  --dividend.custom_field20
    optional    string    body    自定义字段
  --dividend.custom_field21
    optional    string    body    自定义字段
  --dividend.custom_field22
    optional    string    body    自定义字段
  --dividend.custom_field23
    optional    string    body    自定义字段
  --dividend.custom_field24
    optional    string    body    自定义字段
  --dividend.custom_field25
    optional    string    body    自定义字段
  --dividend.custom_field26
    optional    string    body    自定义字段
  --dividend.custom_field27
    optional    string    body    自定义字段
  --dividend.custom_field28
    optional    string    body    自定义字段
  --dividend.custom_field29
    optional    string    body    自定义字段
  --dividend.custom_field30
    optional    string    body    自定义字段
  --dividend.custom_field31
    optional    string    body    自定义字段
  --dividend.custom_field32
    optional    string    body    自定义字段
  --dividend.custom_field33
    optional    string    body    自定义字段
  --dividend.custom_field34
    optional    string    body    自定义字段
  --dividend.custom_field35
    optional    string    body    自定义字段
  --dividend.custom_field36
    optional    string    body    自定义字段
  --dividend.custom_field37
    optional    string    body    自定义字段
  --dividend.custom_field38
    optional    string    body    自定义字段
  --dividend.custom_field39
    optional    string    body    自定义字段
  --dividend.custom_field40
    optional    string    body    自定义字段
  --dividend.on_time
    optional    string    body    是否按时
  --divisor
    optional    object    body    指标分母过滤条件
  --metric_type
    optional    string    body    指标类型
  --sprint_id
    optional    string    body    迭代ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ShowCompletionRate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ShowCompletionRate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "date_range": "1590940800000,1593446400000",
    "dividend": {
      "custom_field16": "取值范围根据自定义类型",
      "custom_field17": "取值范围根据自定义类型",
      "custom_field18": "取值范围根据自定义类型",
      "custom_field19": "取值范围根据自定义类型",
      "custom_field20": "取值范围根据自定义类型",
      "custom_field21": "取值范围根据自定义类型",
      "custom_field22": "取值范围根据自定义类型",
      "custom_field23": "取值范围根据自定义类型",
      "custom_field24": "取值范围根据自定义类型",
      "custom_field25": "取值范围根据自定义类型",
      "custom_field26": "取值范围根据自定义类型",
      "custom_field27": "取值范围根据自定义类型",
      "custom_field28": "取值范围根据自定义类型",
      "custom_field29": "取值范围根据自定义类型",
      "custom_field30": "取值范围根据自定义类型",
      "custom_field31": "取值范围根据自定义类型",
      "custom_field32": "取值范围根据自定义类型",
      "custom_field33": "取值范围根据自定义类型",
      "custom_field34": "取值范围根据自定义类型",
      "custom_field35": "取值范围根据自定义类型",
      "custom_field36": "取值范围根据自定义类型",
      "custom_field37": "取值范围根据自定义类型",
      "custom_field38": "取值范围根据自定义类型",
      "custom_field39": "取值范围根据自定义类型",
      "custom_field40": "取值范围根据自定义类型",
      "on_time": "ontime|all"
    },
    "divisor": {},
    "metric_type": "completion_rate|bug_density|bugs_per_developer",
    "sprint_id": "234567"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ShowCompletionRate --cli-profile=profileName --cli-jsonInput=request.json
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
"{\n  \"dividend_value\": 15,\n  \"divisor_value\": 20,\n  \"metric_name\": \"completion_rate|bug_density|bugs_per_developer\",\n  \"metric_value\": 0.8945,\n  \"project_id\": \"eace9c0a00574de6878ab580daa9a317\",\n  \"project_name\": \"我的项目\"\n}"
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
