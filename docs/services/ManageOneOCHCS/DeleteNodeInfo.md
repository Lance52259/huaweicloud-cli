# DeleteNodeInfo

删除卡片关联节点,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/mosmservice/v1/node-info/operation`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ipAddress
    required    string    query    ip地址
```

## 请求示例

```bash
hcloud ManageOneOCHCS DeleteNodeInfo --cli-profile=profileName --ipAddress=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "isSuccess": "success",
  "message": "delete success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
