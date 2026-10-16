# DeleteSubnetPool

删除subnetpool。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`DELETE /v2.0/subnetpools/{{subnetpool_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnetpool_id
    required    string    path    1、功能说明：待删除subnetpool的ID
    2、取值范围：标准UUID
    3、约束：N/A
    4、默认值：N/A
    5、权限：N/A
```

## 请求示例

```bash
hcloud VPC DeleteSubnetPool/v2 --cli-profile=profileName --subnetpool_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
