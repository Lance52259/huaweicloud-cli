# ListServerlessAssetDetail

查询Serverless资产详细信息--接口已废弃

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/serverless/asset/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    query    **参数解释**:
    资产ID，基于参数category决定维度（比如category=container时，asset_id为容器id）
    **约束限制**：
    不涉及
    **取值范围**:
    字符长度0-255位
    **默认取值**：
    不涉及
  --category
    required    string    query    **参数解释**：
    资产维度
    **约束限制**：
    不涉及
    **取值范围**：
    - container : 容器维度
    **默认取值**：
    container
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ListServerlessAssetDetail --cli-profile=profileName --project_id=value --asset_id=value --category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度0-255位
  container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-255位
  container_status
    string    **参数解释**:
    容器状态
    **取值范围**:
    - Running：运行中。
    - Terminated：终止。
    - Waiting：等待。
  workload_id
    string    **参数解释**:
    负载id
    **取值范围**:
    字符长度0-255位
  workload_name
    string    **参数解释**:
    负载名称
    **取值范围**:
    字符长度0-255位
  workload_type
    string    **参数解释**:
    负载类型
    **取值范围**:
    字符长度0-255位
  cluster_id
    string    **参数解释**:
    集群id
    **取值范围**:
    字符长度0-64位
  cluster_name
    string    **参数解释**:
    所属集群
    **取值范围**:
    字符长度0-64位
  namespace
    string    **参数解释**:
    命名空间
    **取值范围**:
    字符长度0-64位
  pod_id
    string    **参数解释**:
    pod id
    **取值范围**:
    字符长度0-64位
  pod_name
    string    **参数解释**:
    实例名称
    **取值范围**:
    字符长度0-255位
  pod_ip
    string    **参数解释**:
    实例ip
    **取值范围**:
    字符长度0-255位
  image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-255位
  image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-255位
  create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    取值0-4071095999000
  labels
    string    **参数解释**:
    标签列表
    **取值范围**:
    字符长度0-255位
  cpu_limit
    string    **参数解释**:
    cpu限制
    **取值范围**:
    字符长度0-64位
  memory_limit
    string    **参数解释**:
    内存限制
    **取值范围**:
    字符长度0-64位
  command
    string    **参数解释**:
    启动命令
    **取值范围**:
    字符长度0-65535位
  args
    string    **参数解释**:
    启动命令参数
    **取值范围**:
    字符长度0-65535位
  working_dir
    string    **参数解释**:
    工作目录
    **取值范围**:
    字符长度0-65535位
  port_info.[N].container_port
    integer    容器端口
  port_info.[N].host_ip
    string    主机IP
  port_info.[N].host_port
    integer    主机端口
  port_info.[N].port_name
    string    端口名称
  port_info.[N].protocol
    string    端口协议，举例如下
    -TCP,默认TCP
    -UDP
  mount_list.[N].host_path
    string    主机路径
  mount_list.[N].mount_path
    string    挂载路径
  mount_list.[N].mount_propagation
    string    挂载传播方式
  mount_list.[N].read_only
    boolean    是否只读
  mount_list.[N].mount_name
    string    卷名称
  mount_list.[N].sub_path
    string    子路径
  mount_list.[N].sub_path_expr
    string    子路径表达式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "args": "hss-test 30",
  "cluster_id": "23e024c5-0bd0-11f0-ab99-0255ac1001b3",
  "cluster_name": "hss-test-cluster",
  "command": "/pause",
  "container_id": "7b64a80a9b78cd0a2bab2c6ae79969faf028130f08bcab676bb06b850a6ed222",
  "container_name": "hss-test",
  "container_status": "Running",
  "cpu_limit": "500m",
  "create_time": 1761535684279,
  "image_id": "ee767c0a1695c44d159a2d144eece4511bb303c23fcacf324dcdbd33b117fa6d",
  "image_name": "hss-tomcat",
  "labels": "string",
  "memory_limit": "512M",
  "mount_list": [
    {
      "host_path": "/opt/test/hss",
      "mount_name": "hss_volume",
      "mount_path": "/opt/test/hss",
      "mount_propagation": "shared",
      "read_only": false,
      "sub_path": "/etc/nginx/nginx.conf",
      "sub_path_expr": "$(POD_NAME)/$(CONTAINER_NAME)"
    }
  ],
  "namespace": "aaa",
  "pod_id": "f94a8937-0380-47b8-9425-24bce282941d",
  "pod_ip": "192.168.1.1",
  "pod_name": "image-sync-job-test",
  "port_info": [
    {
      "container_port": 22,
      "host_ip": "192.168.1.2",
      "host_port": 8088,
      "port_name": "端口名称",
      "protocol": "TCP"
    }
  ],
  "working_dir": "/opt/hss/agent",
  "workload_id": "6578swaqcd0a2basw82938swq8130f08bcabssw1qzwew",
  "workload_name": "hss-test",
  "workload_type": "deployment"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
