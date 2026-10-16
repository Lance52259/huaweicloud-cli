# BatchExecuteAssetAction

该接口用批量资产操作。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-assets/batch-action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --action
    required    string    body    批量操作命令.
    * DELETE：删除
    * DELETE_FORCE：强制删除，该模式会立即删除资产
    * RESTORE：恢复
    * UNACTIVE：取消激活
    * ACTIVE：激活
    * SHARE：共享
    * UNSHARE：取消共享
  --asset_ids.[N]
    required    array<string>    body    资产ID列表
  --params
    optional    string    body    操作参数
```

## 请求示例

1. 执行 `hcloud MetaStudio BatchExecuteAssetAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio BatchExecuteAssetAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "asset_ids": [
      {}
    ],
    "params": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio BatchExecuteAssetAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].ret_status
    string    处理状态。
    * SUCCESS：成功
    * FAILED：失败
  results.[N].asset_ids.[N]
    array<string>    资产ID列表
  results.[N].error_info.error_code
    string    错误码。
  results.[N].error_info.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "asset_ids": [
        "xxxxx1",
        "xxxxx2"
      ],
      "ret_status": "SUCESS"
    },
    {
      "asset_ids": [
        "xxxx3",
        "xxxx4"
      ],
      "error_info": {
        "error_code": "MSS.xxxxxx",
        "error_msg": "权限不足"
      },
      "ret_status": "FAILED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
