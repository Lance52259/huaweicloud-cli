# RegisterImage

将指定Region和ID的IMS镜像注册到边缘IEC-IMS; 
注意指定的Region必须在当前IEC-IMS支持的Region列表中。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/images/register`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    optional    string    body    注册到边缘云上的公有云IMS的私有镜像id。
  --region_id
    optional    string    body    原私有镜像所在公有云的region。
```

## 请求示例

```bash
hcloud IEC RegisterImage --cli-profile=profileName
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
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
