# ShowSystemInstance

根据系统标识查询单个对接系统基本信息。(仅限于WAN场景使用)

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/system-access/v1/access/instance/{{instanceId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instanceId
    required    string    path    系统标识。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowSystemInstance --cli-profile=profileName --instanceId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createTime": 1482999727175,
  "hostName": "x.x.x.x",
  "lastModifyTime": 1482999727175,
  "name": "x.x.x.x",
  "nativeId": "x.x.x.x",
  "product": "controller",
  "productName": "U2000",
  "protocol": "HTTPS",
  "regionId": "1",
  "regionName": "Global",
  "systemId": "4421843397506419596",
  "vendor": "HUAWEI",
  "version": "v1"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
