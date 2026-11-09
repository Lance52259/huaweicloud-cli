# TransferAsset

转移资产给其他用户

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-assets-action/transfers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_ids.[N]
    required    array<string>    body    资产ID列表
  --dest_project_id
    required    string    body    目标用户ID
  --auto_accept
    optional    boolean    body    是否自动接收,管理员可用
  --auto_active
    optional    boolean    body    是否自动激活,管理员可用
  --is_need_billing
    optional    boolean    body    资产转移时，是否需要从接收方扣减资源（产生计费话单）
  --memo
    optional    string    body    备注信息
  --transfer_job_id
    optional    string    body    转移任务ID，仅在transfer_type=TRANSFER_BACK时需要填写。
  --transfer_type
    optional    string    body    **参数解释**：
    转移类型。默认值是TRANSFER_OUT。
    **约束限制**：
    * 只有管理员或者开了资产转移白名单租户才有权限转出资产。
    * 普通租户有权限转回已接收成功的资产，转回给转移发起方。
    **取值范围**：
    * TRANSFER_OUT: 资产转出
    * TRANSFER_BACK：资产转回
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio TransferAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio TransferAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_ids": [
      {}
    ],
    "auto_accept": true,
    "auto_active": true,
    "dest_project_id": "string",
    "is_need_billing": true,
    "memo": "string",
    "transfer_job_id": "string",
    "transfer_type": "TRANSFER_OUT"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio TransferAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    资产转移任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "6a6a1f8354f64dd9b9a614def7b59d83"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
