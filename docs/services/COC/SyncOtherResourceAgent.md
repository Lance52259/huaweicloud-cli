# SyncOtherResourceAgent

同步线下IDC资源Agent信息。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/other-resources/uniagent/sync`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_infos.[N].id
    optional    string    body    **参数解释：**
    资源在coc-cmdb存储的id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --resource_infos.[N].region_id
    optional    string    body    **参数解释：**
    资源所属的region id。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源对应区域id。
    **默认取值：**
    不涉及。
  --resource_infos.[N].resource_id
    optional    string    body    **参数解释：**
    资源id。
    **约束限制：**
    不涉及。
    **取值范围：**
    用户选择的资源对应的资源id。
    **默认取值：**
    不涉及。
  --vendor
    optional    string    body    **参数解释：**
    云厂商。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 华为云资源同步时，可以不传。
    - 阿里云资源同步时，传ALI。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC SyncOtherResourceAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC SyncOtherResourceAgent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resource_infos": [
      {
        "id": "string",
        "region_id": "string",
        "resource_id": "string"
      }
    ],
    "vendor": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC SyncOtherResourceAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "ed0e78ed-91ee-4ef1-ad9f-39daea9cd352"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
