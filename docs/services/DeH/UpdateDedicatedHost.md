# UpdateDedicatedHost

该接口用于变更专属主机的“auto_placement”和“name”属性。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/dedicated-hosts/{{dedicated_host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dedicated_host_id
    required    string    path    专属主机ID。
    
    可以从专属主机控制台查询，或者通过调用查询专属主机列表API获取。
  --dedicated_host.auto_placement
    optional    string    body    在创建云服务器时（未指定专属主机ID），是否允许云服务器自动分配在一台可用的专属主机上。
    
    取值范围：“on”或“off”。
  --dedicated_host.name
    optional    string    body    专属主机名称。
```

## 请求示例

```bash
hcloud DeH UpdateDedicatedHost --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
