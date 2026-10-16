# DeleteCluster

集群ID为集群唯一标识，根据集群ID删除指定集群。
如下状态的集群不允许删除：
- 创建中
- 扩容中

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言类型
  --cluster_id
    required    string    path    集群ID。
    
    获取方法：在ClooudTable控制台，单击要查询的集群名称进入集群详情页，获取“集群ID"。
```

## 请求示例

```bash
hcloud CloudTable DeleteCluster --cli-profile=profileName --project_id=value --X-Language=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
