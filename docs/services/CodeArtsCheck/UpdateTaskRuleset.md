# UpdateTaskRuleset

修改任务规则集。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`PUT /v2/tasks/{{task_id}}/ruleset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    任务ID
  --[N].if_use
    required    string    body    **参数解释：**
    是否启用。
    **约束限制:**
    不涉及。
    **取值范围：**
    - 0：不启用。
    - 1：启用。
    **默认取值：**
    不涉及。
  --[N].language
    required    string    body    **参数解释：**
    检查语言，支持的语言请关注服务更新特性文档。
    **约束限制:**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --[N].rule_set_id
    required    string    body    **参数解释：**
    规则集ID。
    **约束限制:**
    长度为[1~32]个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --[N].status
    required    string    body    **参数解释：**
    新/老数据。
    **约束限制:**
    不涉及。
    **取值范围：**
    1
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck UpdateTaskRuleset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "if_use": "1",
    "language": "cpp",
    "rule_set_id": "7be4cf0bec9d4bfd8d07077c77329884",
    "status": "1"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
