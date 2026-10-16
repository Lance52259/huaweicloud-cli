# UpdateClusterSsh

开启/关闭集群节点授权

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`PUT /v1/cluster/{{cluster_id}}/ssh`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cluster_id
    required    string    path    集群ID
  --enable
    required    boolean    query    开启/关闭集群节点授权
  --expire_time
    optional    number    query    开启集群节点授权截止时间，仅enable为true时需要传递，如不传该值默认为1天授权时间
```

## 请求示例

```bash
hcloud MRS UpdateClusterSsh/v1 --cli-profile=profileName --cluster_id=value --enable=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
