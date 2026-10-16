# UpdateUnbindPublic

该接口用于关闭公网访问。包周期类型的集群不支持通过api进行关闭公网访问。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/close`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定关闭公网访问集群ID。
  --eip.bandWidth.size
    optional    integer    body    带宽大小。单位：Mbit/s
```

## 请求示例

```bash
hcloud CSS UpdateUnbindPublic/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    操作行为。固定为：unbindZone，表示解绑成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "unbindZone"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
