# DeleteCedential

该接口用于删除访问地图数据服务的凭证。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`DELETE /v1/map/credentials/{{clientid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clientid
    required    string    path    待删除的key的id。
```

## 请求示例

```bash
hcloud MapDS DeleteCedential --cli-profile=profileName --clientid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
