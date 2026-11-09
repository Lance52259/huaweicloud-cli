# AcceptScript

功能：审批脚本。
约束条件：只有创建脚本填写了审批人，脚本为待审批状态才能审批。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/job/scripts/{{script_uuid}}/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文。
  --x-project-id
    optional    string    header    项目ID。
  --x-user-profile
    optional    string    header    IAM5.0用户信息。
  --script_uuid
    required    string    path    脚本Uuid
  --status
    required    string    body    审批状态
    APPROVED:审批通过
    REJECTED:审批不通过
  --comments
    optional    string    body    审批意见
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC AcceptScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC AcceptScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "comments": "通过",
    "status": "APPROVED"
  },
  "path": {
    "script_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC AcceptScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    boolean    审批结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
