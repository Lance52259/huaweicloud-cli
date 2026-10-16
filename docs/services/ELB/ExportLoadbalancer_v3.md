# ExportLoadbalancer

导出负载均衡器实例

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/export-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template.loadbalancer_ids.[N]
    required    array<string>    body    需要导出的负载均衡器id。
  --template.export_address
    optional    boolean    body    是否导出负载均衡器的vip_address、ipv6_vip_address。
    
    取值：
    - true：
    	- 导出私网地址。
        - 导入时，若原负载均衡器的私网地址已被占用，需要手动规划新的IPv4私网IP、IPv6地址。
    - false：
    	- 不导出私网地址。
        - 导入时，自动分配IPv4私网IP、IPv6地址。
  --template.export_member
    optional    boolean    body    是否导出member，仅当reuse_pool是false是生效。
    reuse_pool为false时，转发模式为主备转发的pool下的member不受该字段控制，member和pool是一体的，一起导出具体信息。
    
    取值：
    - true：
      - 导出转发模式为负载均衡的pool下member的具体信息。
      - 导入时会新建member。
    
    - false：不导出转发模式为负载均衡的pool下的member信息。
  --template.listener_ids.[N]
    optional    array<string>    body    需要导出的监听器id。
    
    取值：
    - 不传：
    	- 导出负载均衡器和该负载均衡器使用的云日志、标签。
        - 导出负载均衡器下所有的监听器及该监听器关联的资源（自定义安全策略、IP地址组、后端服务器组、后端服务器、健康检查、转发策略、转发规则等）。
        - 当负载均衡器下监听器超过50个时，无法导出。
    - 空列表：
    	- 导出负载均衡器和该负载均衡器使用的云日志、标签。
        - 不导出监听器及监听器关联的资源（自定义安全策略、IP地址组、后端服务器组、后端服务器、健康检查、转发策略、转发规则等）。
    - 非空列表：
    	- 导出负载均衡器和该负载均衡器使用的云日志、标签。
        - 导出指定的监听器及该监听器关联的资源（自定义安全策略、IP地址组、后端服务器组、后端服务器、健康检查、转发策略、转发规则等）。
    
    推荐有关联关系的listener一起导出。如http监听器和它重定向到的https监听器；https监听器和它升级的quic监听器。
  --template.reuse_ipgroup
    optional    boolean    body    是否复用已有ipgroup，仅当ipgroup.enable_ipgroup为true时导出。
    若原监听器使用的是whitelist，模板中会将whitelist转为ipgroup导出。
    
    取值：
    - true：
    	- 仅导出当前监听器使用的ipgroup_id。
    	- 导出的模板中监听器的ipgroup.ipgroup_id是变量（ipgroup.enable_ipgroup，ipgroup.type保持原值），默认值是当前监听器使用的值。
    
    - false：
    	- 导出当前监听器使用ipgroup的具体信息。
    	- 导入时会新建ipgroup，并使用新建的ipgroup作为监听器的ipgroup_id。
  --template.reuse_pool
    optional    boolean    body    是否复用已有pool
    
    取值：
    - true：
    
        - 仅导出当前监听器和转发策略使用的pool_id。
    
        - 导入时，使用当前监听器使用的pool作为导入监听器的default_pool_id创建监听器，使用当前监听器下转发策略使用的pool作为导入转发策略的redirect_pool_id创建转发策略。
    
    - false：
    
    	- 导出当前监听器和转发策略使用的pool的具体信息
    
    	- 导入时会新建pool，并使用新建的pool作为监听器的default_pool_id，redirect_pool_id。
  --template.reuse_security_policy
    optional    boolean    body    是否复用已有的自定义安全策略。
    
    取值：
    - true：
    	- 仅导出当前监听器使用的security_policy_id。
    	- 导出的模板中监听器的security_policy_id是变量，默认值是当前监听器使用的值。
    
    - false：
    	- 导出当前监听器使用自定义安全策略的具体信息。
    	- 导入时会新建自定义安全策略，并使用新建的自定义安全策略作为监听器的security_policy_id。
```

## 请求示例

1. 执行 `hcloud ELB ExportLoadbalancer/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ExportLoadbalancer/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "template": {
      "export_address": true,
      "export_member": true,
      "listener_ids": [
        {}
      ],
      "loadbalancer_ids": [
        {}
      ],
      "reuse_ipgroup": true,
      "reuse_pool": true,
      "reuse_security_policy": true
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB ExportLoadbalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3ccae6c1-615c-48b4-82b5-abfcdcb82849",
  "loadbalancer_list": [
    {
      "id": "00ac869a-16f2-4335-b40a-15f277604f18"
    }
  ],
  "request_id": "53013c36-751b-4687-9819-cc0bb609468c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
