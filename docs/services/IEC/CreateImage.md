# CreateImage

使用指定边缘实例的系统盘创建边缘私有镜像。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/images/create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    body    边缘实例名称。
  --name
    required    string    body    边缘私有镜像名称。
```

## 请求示例

```bash
hcloud IEC CreateImage --cli-profile=profileName --instance_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
  image_id
    string    创建镜像的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_id": "25715939-e38a-11ea-860f-fa1640495574",
  "job_id": "2410c1c0e38a11ea860ffa1640495574"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
