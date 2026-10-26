# ListDestinations

查询目标数据源列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/destinations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --rule_id
    required    string    path    规则ID
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA ListDestinations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListDestinations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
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
hcloud ROMA ListDestinations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].destination_id
    integer    目标数据源ID
  items.[N].destination_type
    integer    操作类型，枚举值:0-目标端为本ROMA实例内MQS； 7-目标端为设备
  items.[N].app_id
    string    应用ID，目标端为0时需明确对方的APP_ID
  items.[N].destination_name
    string    目标数据源名称
  items.[N].topic
    string    目标数据源主题
  items.[N].server
    string    目标端数据源服务
  items.[N].token
    string    目标端数据源token
  items.[N].tag
    string    目标数据源标签
  items.[N].mqs_sasl_ssl
    boolean    目标端数据源MQS的SASL字段是否需要支持SSL加密
  items.[N].user_name
    string    目标数据源用户名
  items.[N].password
    string    目标数据源密码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
