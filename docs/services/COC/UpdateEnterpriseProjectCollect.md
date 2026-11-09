# UpdateEnterpriseProjectCollect

更新企业项目收藏。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/enterprise-project-collect`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ep_id_list.[N]
    required    array<string>    body    **参数解释：**
    收藏配置中已选的企业项目，组成企业项目收藏列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    required    string    body    **参数解释：**
    唯一标识id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --user_id
    optional    string    body    **参数解释：**
    用户id。
    **取值范围：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateEnterpriseProjectCollect --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateEnterpriseProjectCollect --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ep_id_list": [
      {}
    ],
    "id": "string",
    "user_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateEnterpriseProjectCollect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "67f377fb82f8e23d90f75574"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
