# AuthorizeActionApiToInstance

API授权操作（授权/取消授权/申请/续约）。
- API主动授权：  API审核人可发起，API主动授权成功后，在有效期内，APP即可访问该API。API授权包含授权和续约两部分功能。
    * 授权：授权会给予APP在有效期内访问API的权利。
    * 续约：续约会更新授权有效期，仅支持延长有效期，不能减少。
- API解除授权：  API审核人可发起，解除API对APP的授权关系。解除授权后，APP将不再能够调用该API。API解除已授权的APP关系，需要为APP预留至少2天的准备时间。
- APP解除授权：  APP所有者可发起，解除API对APP的授权关系。解除授权后，APP将不再能够调用该API。APP解除自己的授权关系，无需预留准备时间。
- APP申请授权：  APP所有者可发起，APP申请API后，待API的审核人完成审核，APP即可访问该API。授权会给予APP在有效期内访问API的权利，需要API审核。
- APP申请续约：  APP所有者可发起，续约会更新授权有效期，仅支持延长有效期，不能减少，需要API审核。
> * 申请自己的API推荐采用API主动授权/续约，无需审核。
> * 自己的应用推荐采用APP解除授权，无需预留准备时间。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/apis/authorize/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --api_id
    optional    string    body    api编号
  --app_id
    optional    string    body    app编号
  --apply_type
    optional    string    body    申请类型
  --instance_id
    optional    string    body    集群编号
  --time
    optional    string    body    截止时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio AuthorizeActionApiToInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio AuthorizeActionApiToInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_id": "47046fe7830c1be77cb0dc23bd86afa5",
    "app_id": "908489209a320df61607355c57c82882",
    "apply_type": "APPLY_TYPE_AUTHORIZE",
    "instance_id": "APIG",
    "time": "2021-01-01T10:00:00.000Z"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio AuthorizeActionApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
