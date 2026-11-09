# UpdateRepo

更新租户组织下的镜像概要信息，包括镜像类型、是否公有、描述信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称。小写字母或数字开头，后面跟小写字母、数字、小数点、斜杠、下划线或中划线（其中下划线最多允许连续两个，小数点、斜杠、下划线、中划线不能直接相连），小写字母或数字结尾，1-128个字符。
  --is_public
    required    boolean    body    是否为公共仓库，可选值为true或false。
  --category
    optional    string    body    仓库类型，可设置为app_server, linux, framework_app, database, lang, other, windows, arm。
  --description
    optional    string    body    镜像仓库的描述信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR UpdateRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateRepo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "linux",
    "description": "test_description",
    "is_public": true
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
hcloud SWR UpdateRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
