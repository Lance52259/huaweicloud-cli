# ListPortResults

获取网站端口扫描结果

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/results/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

```bash
hcloud CodeArtsInspector ListPortResults/v3 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    端口总数
  data.[N].port
    integer    端口号
  data.[N].service
    string    服务
  data.[N].protocol
    string    端口协议:
      * TCP
      * UDP
  data.[N].status
    string    端口状态:
      * filtered - 过滤的
      * open - 开放
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "port": 22,
      "protocol": "TCP",
      "service": "Secure Shell (SSH), secure logins, file transfers (scp, sftp) and port forwarding",
      "status": "open"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
