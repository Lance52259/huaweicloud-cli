# ShowVNC

从系统中获取查询VNC域名配置信息。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/regions/{{region_id}}/vnc-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region_id
    required    string    path    HUAWEI CLOUD Stack 场景，入参是地域ID，长度范围0~32字符；NFVI场景，入参是资源池ID，长度范围0~64字符。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowVNC --cli-profile=profileName --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vnc_info": {
    "external": {
      "ip_version": "6",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    },
    "internal": {
      "ip_version": "4",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    }
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
