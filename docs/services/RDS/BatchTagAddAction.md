# BatchTagAddAction

批量添加标签。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 01 /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --action
    required    string    body    操作标识（区分大小写）：创建时为“create”。
  --tags.[N].key
    required    string    body    标签键。长度为1-128个unicode字符。
    可以包含任何语种字母、数字、空格和_.:=+-@，
    但首尾不能含有空格，不能以sys开头。
  --tags.[N].value
    required    string    body    标签值。最大长度255个unicode字符。
    可以为空字符串。可以包含任何语种字母、数字、空格和_.:=+-@，
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS BatchTagAddAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchTagAddAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS BatchTagAddAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
