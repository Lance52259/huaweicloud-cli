# UpgradeNodePool

该API用于同步节点池中已有节点的配置
> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/operation/upgrade`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --nodepool_id
    required    string    path    **参数解释**：
    选择需要同步/升级的节点池
    **约束限制**：
    不涉及
    **取值范围**：
    - 节点池ID：同步指定节点池中的配置，节点池ID获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    - DefaultPool：升级默认节点池的配置
    
    **默认取值**：
    不涉及
  --spec.nodePoolID
    required    string    body    **参数解释**：
    节点池ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --apiVersion
    optional    string    body    API版本，固定值“v3”。
  --kind
    optional    string    body    API类型，固定值“NodePool”。
  --metadata.annotations.{*}
    optional    string    body    节点池的注解，以key value对表示。仅用于查询，不支持请求时传入，填写无效。
  --metadata.creationTimestamp
    optional    string    body    创建时间
  --metadata.name
    optional    string    body    节点名池名称。
    
    > 命名规则：
    >
    >  - 以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围1-50位，且不能以中划线(-)结尾。
    >
    >  - 不允许创建名为 DefaultPool 的节点池。
  --metadata.resourceVersion
    optional    integer    body    **参数解释**：
    节点池最后更新时间的时间戳。
    **约束限制**：
    创建节点池时自动记录，不支持传入。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.uid
    optional    string    body    节点池的uid。创建成功后自动生成，填写无效
  --metadata.updateTimestamp
    optional    string    body    更新时间
  --spec.force
    optional    boolean    body    Pod无法驱逐时，是否强制重置。
  --spec.maxUnavailable
    optional    integer    body    **参数解释**：
    每批最大同步节点。节点升级时，允许节点不可用的最大数量。节点重置方式进行同步时节点将不可用，请合理设置该参数，尽量避免出现集群节点不可用数量过多导致Pod无法调度的情况。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1-20]
    **默认取值**：
    不涉及
  --spec.nodeIDs.[N]
    optional    array<string>    body    **参数解释**：
    本次操作同步的节点池中选择的节点ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeTemplate.lifeCycle.postInstall
    optional    string    body    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeTemplate.lifeCycle.preInstall
    optional    string    body    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeTemplate.lifeCycle.waitPostInstallFinish
    optional    boolean    body    **参数解释：**
    该参数用于控制重置/纳管/批量重置节点时， **post-install脚本执行完成前允许节点调度** 的行为。当操作的节点属于节点池时，以节点池相关配置为准。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
  --spec.nodeTemplate.login.removeSSHKey
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.nodeTemplate.login.removeUserPassword
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.nodeTemplate.login.sshKey
    optional    string    body    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeTemplate.login.userPassword.password
    optional    string    body    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  --spec.nodeTemplate.login.userPassword.username
    optional    string    body    登录帐号，默认为“root”
  --spec.nodeTemplate.volumeConfig.volumeResetPolicy
    optional    string    body    **参数解释**：
    节点重置时磁盘数据的保留策略。
    不传或该字段为空时，默认使用reset_managed_volumes策略清空由CCE管理的数据盘。
    **约束限制**：
    当保留自定义挂载卷时，挂载到指定目录与作为持久存储卷的高级配置不允许修改。
    **取值范围**：
    - reset_managed_volumes：清空由CCE管理的数据盘。
    - retain_custom_volumes：保留用户自定义挂载卷（包括挂载到指定目录的卷和用作本地持久卷的卷），集群版本需为v1.29.15-r90、v1.30.14-r90、v1.31.14-r50、v1.32.13-r20、v1.33.12-r0、v1.34.8-r0、v1.35.5-r0、v1.36.1-r10或以上版本。
    
    **默认取值**：
    reset_managed_volumes
  --spec.retryTimes
    optional    integer    body    -
  --spec.skippedNodes.[N]
    optional    array<string>    body    -
  --spec.validateStorage
    optional    boolean    body    **参数解释**：
    是否在同步节点池任务下发前校验节点storage参数。如果开启校验，当存在节点storage参数异常时接口将直接返回错误；如果不开启校验，接口将先下发同步节点池任务，当存在节点storage参数异常时，同步节点池任务将失败。
    **约束限制**：
    当开启节点storage参数校验时，每次同步的节点池节点个数不能大于200个。
    **取值范围**：
    - false：不校验节点storage参数
    - true：校验节点storage参数
    
    **默认取值**：
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE UpgradeNodePool/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpgradeNodePool/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "name": "string",
      "resourceVersion": 0,
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "force": true,
      "maxUnavailable": 0,
      "nodeIDs": [
        {}
      ],
      "nodePoolID": "string",
      "nodeTemplate": {
        "lifeCycle": {
          "postInstall": "string",
          "preInstall": "string",
          "waitPostInstallFinish": true
        },
        "login": {
          "removeSSHKey": true,
          "removeUserPassword": true,
          "sshKey": "string",
          "userPassword": {
            "password": "string",
            "username": "string"
          }
        },
        "volumeConfig": {
          "volumeResetPolicy": "reset_managed_volumes"
        }
      },
      "retryTimes": 0,
      "skippedNodes": [
        {}
      ],
      "validateStorage": true
    }
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE UpgradeNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobid
    string    **参数解释**：
    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobid": "7b9a1695-ab29-11ef-a522-0255ac101231"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
