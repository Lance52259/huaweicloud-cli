# UpdateBandwidth

修改云手机使用的共享带宽大小，本接口只适用于使用系统定义网络的服务器。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cloud-phone/bandwidths/{{band_width_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --band_width_id
    required    string    path    带宽id。
  --band_width_size
    required    integer    body    - 小于等于300Mbit/s：默认最小增长步长为1Mbit/s。
    - 300Mbit/s~1000Mbit/s：默认最小增长步长为50Mbit/s。
    - 大于1000Mbit/s：默认最小增长步长为500Mbit/s。
```

## 请求示例

```bash
hcloud CPH UpdateBandwidth --cli-profile=profileName --project_id=value --band_width_id=value --band_width_size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  error_msg
    string    任务错误码说明。
  error_code
    string    任务错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
