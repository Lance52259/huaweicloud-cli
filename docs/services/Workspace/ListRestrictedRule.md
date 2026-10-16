# ListRestrictedRule

查询管控规则列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/app-center/app-restricted-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    应用规则名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

```bash
hcloud Workspace ListRestrictedRule --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    规则ID。
  items.[N].name
    string    规则名称。
  items.[N].description
    string    规则描述。
  items.[N].rule.scope
    string    规则范围：
    * `PRODUCT` - 产品
    * `PATH` - 路径
  items.[N].rule.product_rule.identify_condition
    string    识别条件。
  items.[N].rule.product_rule.publisher
    string    发布者名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~1024个字符。
    3. 为空或者*号表示任意匹配。
  items.[N].rule.product_rule.product_name
    string    产品名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  items.[N].rule.product_rule.process_name
    string    进程名称：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  items.[N].rule.product_rule.support_os
    string    操作系统类型，仅内置规则存在该字段。
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
  items.[N].rule.product_rule.version
    string    版本号：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~128个字符。
    3. 为空或者*号表示任意匹配。
  items.[N].rule.product_rule.product_version
    string    产品版本号：
    1. 允许可见字符。
    2. 长度0~128个字符。
  items.[N].rule.path_rule.path
    string    完整路径：
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度0~512个字符。
  items.[N].rule_source
    string    规则来源。
  items.[N].create_time
    string    创建时间。
  items.[N].update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2024-12-25T07:04:55.891Z",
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
      "update_time": "2024-12-25T07:04:55.891Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
