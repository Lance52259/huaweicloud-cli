# MigrateDomain

将CSBS/VBS资源迁移到CBR。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/migrates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --all_regions
    required    boolean    body    是否触发其他区域迁移
  --reservation
    required    number    body    存储库默认扩容比，取值范围0到1
```

## 请求示例

```bash
hcloud CBR MigrateDomain --cli-profile=profileName --all_regions=true --reservation=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cn-north-7": "running"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
