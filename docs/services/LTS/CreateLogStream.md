# CreateLogStream

该接口用于创建某个指定日志组下的日志流

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    租户想创建的日志流所在的日志组的groupid，一般为36位字符串。
  --log_stream_name
    required    string    body    需要创建的日志流名称。
  --enterprise_project_name
    optional    string    body    企业项目名称
    >只能由中文、英文字母、数字、下划线、中划线组成，且不能使用任何大小写形式的“default”；
    描述不超过512个字符。
  --hot_cold_separation
    optional    boolean    body    **参数解释：**
    是否开启智能冷存储。
    **约束限制：**
    开启智能冷存储需要日志存储时间大于7天。开启智能冷存储后，需要设置标准存储层数据的保存时间。标准存储至少需保存7天才能转换为智能冷存储层数据。当日志保存时间大于标准存储层数据保存时间，且小于日志存储时间时，日志数据将自动转换为智能冷存储层数据存储。
    **取值范围：**
    true/false。
    **默认取值：**
    false
  --hot_storage_days
    optional    integer    body    **参数解释：**
    日志流标准存储时间（单位：天），即日志上报到LTS后日志标准存储的时间。
    **约束限制：**
    开启智能冷存储需要日志总存储时间大于7天。
    **取值范围：**
    最小值：7天
    最大值：365天
    **默认取值：**
    不涉及。
  --log_stream_name_alias
    optional    string    body    日志流名称别名
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].value
    optional    string    body    标签值
  --ttl_in_days
    optional    integer    body    日志存储时间
    说明：
    该参数仅对华东-上海一、华北-北京四、华南-广州用户开放。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateLogStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateLogStream --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enterprise_project_name": "value",
    "hot_cold_separation": true,
    "hot_storage_days": 1,
    "log_stream_name": "value",
    "log_stream_name_alias": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1
  },
  "path": {
    "log_group_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  log_stream_id
    string    创建的日志流的Id。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "log_stream_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to create log stream"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
