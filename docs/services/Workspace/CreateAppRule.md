# CreateAppRule

创建应用规则。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/app-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    规则名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度1~64个字符。
  --rule.scope
    required    string    body    规则范围：
    * `PRODUCT` - 产品
    * `PATH` - 路径
  --description
    optional    string    body    规则描述：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
  --rule.path_rule.path
    optional    string    body    完整路径：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~512个字符。
  --rule.product_rule.identify_condition
    optional    string    body    识别条件。
  --rule.product_rule.process_name
    optional    string    body    进程名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  --rule.product_rule.product_name
    optional    string    body    产品名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  --rule.product_rule.product_version
    optional    string    body    产品版本号：
    1. 允许可见字符。
    2. 长度0~128个字符。
  --rule.product_rule.publisher
    optional    string    body    发布者名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~1024个字符。
    3. 为空或者*号表示任意匹配。
  --rule.product_rule.support_os
    optional    string    body    操作系统类型，仅内置规则存在该字段。
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
  --rule.product_rule.version
    optional    string    body    版本号：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateAppRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateAppRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "test",
    "name": "Huawei",
    "rule": {
      "path_rule": {
        "path": "D:\\\\tmp"
      },
      "product_rule": {
        "identify_condition": "productName",
        "process_name": "Huawei.exe",
        "product_name": "HUAWEI",
        "product_version": "1.0.0.1",
        "publisher": "string",
        "support_os": "Windows",
        "version": "1.0.0.1"
      },
      "scope": "PRODUCT"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateAppRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则ID。
  name
    string    规则名称。
  description
    string    规则描述。
  rule.scope
    string    规则范围：
    * `PRODUCT` - 产品
    * `PATH` - 路径
  rule.product_rule.identify_condition
    string    识别条件。
  rule.product_rule.publisher
    string    发布者名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~1024个字符。
    3. 为空或者*号表示任意匹配。
  rule.product_rule.product_name
    string    产品名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  rule.product_rule.process_name
    string    进程名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  rule.product_rule.support_os
    string    操作系统类型，仅内置规则存在该字段。
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
  rule.product_rule.version
    string    版本号：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  rule.product_rule.product_version
    string    产品版本号：
    1. 允许可见字符。
    2. 长度0~128个字符。
  rule.path_rule.path
    string    完整路径：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~512个字符。
  rule_source
    string    规则来源。
  create_time
    string    创建时间。
  update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2024-12-25T07:03:30.065Z",
  "description": "string",
  "id": "string",
  "name": "string",
  "rule": {
    "path_rule": {
      "path": "D:\\\\tmp"
    },
    "product_rule": {
      "identify_condition": "productName",
      "process_name": "Huawei.exe",
      "product_name": "HUAWEI",
      "product_version": "1.0.0.1",
      "support_os": "Windows",
      "version": "1.0.0.1"
    },
    "scope": "PRODUCT"
  },
  "rule_source": "string",
  "update_time": "2024-12-25T07:03:30.065Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
