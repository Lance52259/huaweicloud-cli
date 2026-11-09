# CreateGeminiDbDualActive

为了实现跨区域实例数据同步，GeminiDB提供了异地双活功能，即创建异地双活实例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/dual-active-relationship`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    参数解释
    实例Id，可以调用[5.3.3查询实例列表和详情](x-wc://file=zh-cn_topic_0000001397299481.xml)接口获取。如果未申请实例，可以调用[5.3.1创建实例](x-wc://file=zh-cn_topic_0000001397139461.xml)接口创建。
    约束限制
    不涉及。
    取值范围
    不涉及。
    默认取值
    不涉及。
  --destination_instance_id
    required    string    body    **参数解释：**
    搭建双活目标实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --destination_region
    required    string    body    **参数解释：**
    搭建双活目标实例所在的region。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tables.[N]
    optional    array<string>    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL CreateGeminiDbDualActive --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateGeminiDbDualActive --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "destination_instance_id": "a4d8ea2584e047439a667703c0684119in06",
    "destination_region": "cn-north-4",
    "tables": [
      {}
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
hcloud GaussDBforNoSQL CreateGeminiDbDualActive --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
