# ListPublicIps

查询公网IP


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/publicip-pools`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListPublicIps --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip_pools": [
    {
      "ip_version": "4",
      "ipv4_end": "x.x.x.x",
      "ipv4_start": "x.x.x.x"
    },
    {
      "ip_version": "6",
      "ipv4_end": "x.x.x.x",
      "ipv4_start": "x.x.x.x"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
