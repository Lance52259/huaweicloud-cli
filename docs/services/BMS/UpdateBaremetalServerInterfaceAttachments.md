# UpdateBaremetalServerInterfaceAttachments

修改裸金属服务器弹性网卡的属性

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/baremetalservers/{{server_id}}/os-interface/{{port_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    path    -
  --server_id
    required    string    path    -
  --interface_attachment.delete_on_termination
    required    boolean    body    -
```

## 请求示例

```bash
hcloud BMS UpdateBaremetalServerInterfaceAttachments --cli-profile=profileName --project_id=value --port_id=value --server_id=value --interface_attachment.delete_on_termination=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
