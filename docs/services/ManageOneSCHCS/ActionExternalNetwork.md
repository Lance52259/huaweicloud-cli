# ActionExternalNetwork

关联外部网络。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcvpc/available-external-networks/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --vdc_id
    required    string    body    VDC ID。
  --associate_external_networks.[N]
    optional    array<string>    body    批量关联的外部网络ID。
  --unassociate_all
    optional    boolean    body    去关联所有外部网络。
  --unassociate_external_networks.[N]
    optional    array<string>    body    批量去关联的外部网络ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ActionExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associate_external_networks": [
      {}
    ],
    "cloud_infra_id": "value",
    "unassociate_all": true,
    "unassociate_external_networks": [
      {}
    ],
    "vdc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
