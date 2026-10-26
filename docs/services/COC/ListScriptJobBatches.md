# ListScriptJobBatches

查询：批次列表
返回：批次index、批次标签

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/script/orders/{{execute_uuid}}/batches`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --execute_uuid
    required    string    path    脚本工单的执行Id，取自executeJobScript和ListJobScriptOrders返回体中
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListScriptJobBatches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScriptJobBatches --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListScriptJobBatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].batch_index
    integer    批次索引，从1开始
  data.[N].total_instances
    integer    批次内实例节点数量
  data.[N].rotation_strategy
    string    暂停继续策略
  data.[N].properties
    string    批次标签：
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "batch_index": 1,
      "rotation_strategy": "CONTINUE",
      "total_instances": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
