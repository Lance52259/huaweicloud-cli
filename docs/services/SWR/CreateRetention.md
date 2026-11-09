# CreateRetention

创建镜像老化规则

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --algorithm
    required    string    body    回收规则匹配策略，固定为"or"
  --rules.[N].params
    required    object    body    template是date_rule时，设置params为{"days": "xxx"}
    template是tag_rule时，设置params为{"num": "xxx"}
  --rules.[N].tag_selectors.[N].kind
    required    string    body    匹配规则，label、regexp
  --rules.[N].tag_selectors.[N].pattern
    required    string    body    kind是label时，设置为镜像版本,kind是regexp时，设置为正则表达式
  --rules.[N].template
    required    string    body    回收类型，date_rule、tag_rule
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR CreateRetention --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateRetention --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "algorithm": "string",
    "rules": [
      {
        "params": {},
        "tag_selectors": [
          {
            "kind": "string",
            "pattern": "string"
          }
        ],
        "template": "date_rule"
      }
    ]
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR CreateRetention --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    integer    镜像老化规则id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": 34
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
