# MRS (MRS) Error Codes

This file is the model error code table for all operations of the service MRS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| 0171 | 400 | Failed to collect job log details. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000002 | 400 | The parameter is invalid. | Check whether the parameters are correct according to the API reference. |
| 12000003 | 400 | The cluster does not exist. | Check whether the cluster exists. |
| 12000009 | 400 | The parameter is invalid. | Check whether the parameters are correct according to the API document. |
| 12000012 | 400 | Tasks are being executed in the cluster.
Subcontract period cluster is not allowed for clusters that are in this state.
Scale-out or scale-in is not allowed for clusters that are not in the running state. | Wait until the cluster task is complete and the status changes to Running. |
| 12000013 | 400 | The task node does not exist. | Check whether the node exists. |
| 12000014 | 400 | Failed to scale out the cluster (ID: xxx). The type and the quantity of nodes to be added are xxx and xxx, respectively. | Initiate the call again or contact technical support. |
| 12000018 | 400 | Scale-out or scale-in cannot be performed again because it is in progress. | Wait until the cluster task is complete and the status changes to Running. |
| 12000019 | 400 | Failed to obtain hosts of the cluster. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000021 | 400 | Clusters in the xxx state cannot be terminated. | Wait until the cluster task is complete and the status changes to Running. |
| 120000212 | 400 | Failed to obtain the AZs that you have permission to access. | Try to call the API again. |
| 12000023 | 400 | Failed to obtain cluster details. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000024 | 400 | Yearly/Monthly clusters cannot be terminated. | Do not perform this operation. |
| 12000027 | 400 | Failed to verify the subnet when creating the cluster xxx. | Check whether the number of available subnets meets the requirements for creating a cluster. |
| 12000028 | 400 | The cluster has a maximum of xxx Core and Task nodes. | Try to reduce the number of nodes required in the request. |
| 12000029 | 400 | Failed to obtain the quota. | Try to call the API again. |
| 12000030 | 400 | The requested number of nodes in the cluster exceeds the available quota. | Try to reduce the amount of resources requested or increase available quotas. |
| 12000031 | 400 | The requested number of vCPUs in the cluster exceeds the available quota. | Try to reduce the amount of resources requested or increase available quotas. |
| 12000032 | 400 | The requested memory of the cluster exceeds the available quota. | Try to reduce the amount of resources requested or increase available quotas. |
| 12000033 | 400 | The requested number of disks in the cluster exceeds the available quota. | Try to reduce the amount of resources requested or increase available quotas. |
| 12000034 | 400 | The requested disk capacity of the cluster exceeds the available quota. | Try to reduce the amount of resources requested or increase available quotas. |
| 12000036 | 400 | Failed to obtain product information. | Try to call the API again. |
| 12000038 | 400 | Failed to obtain the security group. | Try to call the API again. |
| 12000041 | 400 | Failed to obtain the cluster list. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000042 | 400 | Failed to create a cluster. | Initiate the call again, or check whether the parameters are correct according to the API reference. |
| 12000043 | 400 | Duplicate cluster name: xxx. | Use another cluster name. |
| 12000044 | 400 | The minimum memory of a Master node is xxx GB. | Increase the memory size of the Master node. |
| 12000045 | 400 | Insufficient quota of the security group. | Increase the security group quota. |
| 12000046 | 400 | Insufficient quota of the security group rule. | Increase the security group rule quota or delete unnecessary security group rules. |
| 12000048 | 400 | Product specification xxx does not exist. | Change the product specifications or AZ. |
| 12000050 | 400 | Incorrect certificate. | Replace the certificate with a correct one. |
| 12000052 | 400 | No access rights. | Check whether the permission meets the requirements. |
| 12000053 | 400 | Invalid billing type. | Check whether the parameters are correct according to the API document. |
| 12000054 | 400 | The operation is not supported. | Do not perform this operation. |
| 12000059 | 400 | Key pair xxx does not exist. | Check whether the key pair exists. If yes, replace it with a correct one. |
| 12000061 | 400 | Failed to submit the job (cluster ID: xxx; job name: xxx; job ID: xxx). | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000062 | 400 | Jobs cannot be submitted to a cluster in the xxx state. | Wait until the cluster task is complete and the status changes to Running. |
| 12000063 | 400 | Spark jobs cannot be submitted. | Check whether the Spark service exists and whether the Spark service is normal. |
| 12000064 | 400 | Jobs cannot be submitted or inquired to a security cluster by API. | Submit the job using a non-security cluster or a client. |
| 12000065 | 400 | Scale-out or scale-in is not available for Yearly/Monthly clusters. | Do not perform this operation. |
| 12000080 | 400 | The status of some nodes is not running in the cluster. Try again later. | Try to call the API again. |
| 12000081 | 400 | The jar_path parameter cannot be left blank if the job type is MapReduce or Spark. | Added the jar_path parameter. |
| 12000082 | 400 | Node groups cannot be deleted in the cluster that is being scaled in or scaled out. | Wait until the cluster task is complete and the status changes to Running. |
| 12000085 | 400 | This interface does not support the cluster of this version.Please use the /v2/{project_id}/clusters/{cluster_id}/job-executions job submit interface. | Use a new API that meets the cluster version requirements. |
| 12000086 | 400 | This cluster version not support s3[an]: schema. Please use the obs: schema. | Use a protocol that matches the cluster version. |
| 12000087 | 400 | Failed to get billing records. | Try to call the API again. |
| 12000090 | 400 | Products of the xxx specifications are no longer available in selected AZ. | Change the product specifications or AZ. |
| 12000092 | 400 | Failed to get metadata of version xxx. | Try to call the API again. |
| 12000093 | 400 | Metadata of version xxx not found. | Check whether the cluster version is correct and use the correct version. |
| 12000094 | 400 | The xxx in xxx version does not support the xxx flavor. | Use another flavor. |
| 12000095 | 400 | Patch xxx is unavailable. | Check whether the patch version is correct. |
| 12000099 | 400 | Topology template of version xxx not found. | Check whether the cluster version is correct. |
| 12000100 | 400 | Failed to stop the cluster. Only running or abnormal clusters can be stopped. | Wait until the cluster task is complete and the status changes to Running or Abnormal. |
| 12000101 | 400 | Failed to start the cluster. Only stopped clusters can be started. | Wait until the cluster task is complete and the status changes to Stopped. |
| 12000104 | 400 | VPC|ECS|DSS|DCC|OpenStack service error. | Try to call the API again. |
| 12000105 | 400 | VPC xxx does not exist. | Check whether the VPC exists. |
| 12000106 | 400 | Key pair xxx does not exist. | Check whether the key pair exists and replace it with a correct one. |
| 12000107 | 400 | Invalid project ID: xxx. | Use a correct project ID. |
| 12000108 | 400 | Failed to verify the EIP when creating the cluster xxx. | Check whether the EIP exists and use a correct EIP. |
| 12000109 | 400 | Failed to bind the EIP to cluster xxx. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. Check whether the EIP exists and use a correct EIP. |
| 12000110 | 400 | Failed to unbind the EIP from cluster xxx. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000111 | 400 | Failed to bind the EIP. The EIP xxx has been bound to another resource. | Use another EIP that is not in use. |
| 12000112 | 400 | The EIP xxx does not exist. | Check whether the EIP exists and use a correct EIP. |
| 12000113 | 400 | Failed to update the EIP. | Check whether the EIP exists and use a correct EIP. |
| 12000114 | 400 | The hive_script_path parameter cannot be left blank if the job type is Hive or SparkScript. | Add the missing parameters as prompted. |
| 12000115 | 400 | The ECS group quota is insufficient. | Increase the quota. |
| 12000116 | 400 | The VPC quota is insufficient. Select the existing VPC or increase the quota. | Increase the quota. |
| 12000117 | 400 | The subnet quota is insufficient. Select the existing subnet or increase the quota. | Increase the quota. |
| 12000118 | 400 | Failed to create the security group rule. | Check whether the security group exists or try again later. |
| 12000119 | 400 | The security group rule already exists. | Do not perform this operation or manually modify the security group. |
| 12000121 | 400 | Failed to submit a request to scale out the Yearly/Monthly cluster.
Scale-out is not allowed because the cluster has an unpaid order. Scale out the cluster again after you pay the order. | Complete the order before performing the operation. |
| 12000122 | 400 | EPS service error. | Try to call the API again. |
| 12000123 | 400 | Failed to update Task node information because the number of Task nodes is not 0. | Remove all nodes from the node group. |
| 12000124 | 400 | In the cluster xxx, the number of Task nodes can be adjusted only using auto scaling. | Rectify the fault based on the error message. |
| 12000125 | 400 | Failed to update Task node information, because the cluster state is scaling out or scaling in. | Wait until the cluster task is complete and the status changes to Running. |
| 12000126 | 400 | Failed to obtain authentication information. | Try to call the API again. |
| 12000127 | 400 | Failed to lock cluster operation. | Try to call the API again. |
| 12000128 | 400 | Failed to unlock cluster operation. | Try to call the API again. |
| 12000129 | 400 | Master node specifications cannot be scaled up for a cluster that is not in the running state. | Wait until the cluster task is complete and the status changes to Running. |
| 12000130 | 400 | Specifications available for scale-up not found. | Use another flavor. |
| 12000131 | 400 | Master node specifications cannot be scaled up for a non-HA cluster. | Rectify the fault based on the error message. |
| 12000132 | 400 | vCPUs and memory cannot be reduced in the specification scale-up. | Rectify the fault based on the error message. |
| 12000133 | 400 | Specification scale-up is not available for this type of nodes. | Rectify the fault based on the error message. |
| 12000134 | 400 | Failed to scale up the Master node specifications. | Try to call the API again. |
| 12000135 | 400 | Master nodes available for specification scale-up not found | Check whether the node exists. |
| 12000138 | 400 | Failed to get max server Group members. | Try to call the API again. |
| 12000139 | 400 | All evs volume type is sellout, please try again later. | Try to call the API again. |
| 12000140 | 400 | Evs volume type:xxx is sellout, please try again later. | Try to call the API again. |
| 12000141 | 400 | The disk size of a node cannot be less than {value} GB. | Rectify the fault based on the error message. |
| 12000142 | 400 | The disk size cannot exceed 32,000 GB. | Rectify the fault based on the error message. |
| 12000209 | 400 | Either a VPC ID or name is required. | Rectify the fault based on the error message. |
| 12000210 | 400 | Either a subnet ID or name is required. | Rectify the fault based on the error message. |
| 12000233 | 400 | Insufficient resources for flavor xxx. Reduce the purchase quantity and try again. Alternatively, select another instance type or flavor, or switch the AZ or region to select your desired product. | Reduce the purchase quantity and try again. Alternatively, select another instance with different types and flavors, or change the region and AZ. |
| 12000234 | 400 | Insufficient resources for the flavor xxx of the node to be scaled out. Reduce the purchase quantity and try again. | Reduce the purchase quantity and try again, or change the specifications. |
| 12000360 | 400 | Cluster name cannot be updated for a cluster that is in the terminating or terminated state. | Wait until the cluster task is complete and the status changes to Running. |
| 12000361 | 400 | Only offline cluster is allowed to modify manager access ip. | Rectify the fault based on the error message. |
| 12000362 | 400 | Cluster id is already exist  or not universally unique identifier format. | Use correct request parameters based on the error message. |
| 12000363 | 400 | The offline cluster with same management node IPs[xxx] already exists. | Modify the request parameters based on the error message. |
| 12003003 | 400 | The group [xxx] is not exist | Please use node group exist in cluster |
| 12005001 | 400 | The number of tags in one cluster must not exceed xxx. | Modify the request parameters based on the error message. |
| 12005002 | 400 | Tag xxx does not comply with the specifications. The tag key and value cannot start or end with a space and cannot contain any of the following characters: =*<>\\,|/. | Modify the request parameters based on the error message. |
| 13000046 | 400 | Security group xxx does not exist. | Check whether the security group exists. |
| MRS.0015 | 400 | The scaling operation failed due to not meeting the scaling conditions. | Please check the detailed reason based on the return body content or contact technical support. |
| MRS.0016 | 400 | The request failed due to restrictions related to the cluster node group. | Please handle the corresponding processing based on the error message in the response body, or contact technical support. |
| MRS.1010 | 400 | The RDS instance whose ID is xxx is not found.
The status (xxx) of RDS instance xxx is abnormal. | Rectify the fault based on the error message. |
| 12000001 | 401 | Invalid authentication. | Check whether the account status and authentication content are normal. |
| 12000136 | 401 | Permission denied. Error message: Policy doesn't allow bss:order:update to be performed. | Obtain related permissions based on the error message. |
| 12000057 | 403 | Failed to obtain the file list. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12005003 | 404 | The tag key xxx does not exist in cluster xxx. | Modify the request parameters based on the error message. |
| 0023 | 400 | Failed to obtain cluster details. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. Check whether the EIP exists and use a correct EIP. |
| 0056 | 400 | Jobs cannot be submitted to a cluster in the xxx state. | Wait until the cluster task is complete and the status changes to Running. |
| 0057 | 400 | Spark jobs cannot be submitted. | Check whether the Spark service exists and whether the Spark service is normal. |
| 0093 | 400 | Metadata of version xxx not found. | Check whether the cluster version is correct. |
| 0160 | 400 | Failed to kill the job. | Initiate the call again or check whether the cluster status is normal. |
| 0161 | 400 | Failed to delete jobs in batches. | Initiate the call again or check whether the cluster status is normal. |
| 0162 | 400 | Failed to query the job. | Initiate the call again or check whether the cluster status is normal. |
| 0165 | 400 | Failed to verify the SQL statement. | Check whether the SQL statement is correct. |
| 0166 | 400 | Failed to query a job list. | Initiate the call again or check whether the cluster status is normal. |
| 0167 | 400 | The v2 job API cannot be accessed. | Use the v1 API. |
| 0168 | 400 | Hive jobs cannot be submitted. | Check whether the Hive service exists and whether the Hive service is normal. |
| 0169 | 400 | Flink jobs cannot be submitted. | Check whether the Flink service exists and whether the Flink service is normal. |
| 0170 | 400 | Failed to collect job log directory information. | Initiate the call again or check whether the cluster status is normal. |
| 0172 | 400 | Failed to collect the SQL job result. | Initiate the call again or check whether the cluster status is normal. |
| 0173 | 400 | Failed to submit the job (cluster ID: xxx; job name: xxx). | Initiate the call again or check whether the cluster status is normal. |
| 0174 | 400 | Failed to query the job. | Initiate the call again or check whether the cluster status is normal. |
| 0175 | 400 | Failed to kill the job. | Try to call the API again. |
| 0176 | 400 | The job does not exist. | Modify the request parameters based on the error message. |
| 0177 | 400 | The number of jobs running in each cluster cannot exceed 10. | Modify the request parameters based on the error message. |
| 0178 | 400 | The job ID cannot be left blank. | Modify the request parameters based on the error message. |
| 0179 | 400 | The job type must be SparkSql or SparkScript. | Modify the request parameters based on the error message. |
| 0180 | 400 | The job is being submitted. | Perform the operation after the current operation is complete. |
| 0181 | 400 | The SQL job result collection is empty. | Initiate the call again or check whether the cluster status is normal. |
| 0182 | 400 | Failed to read the SQL job result. | Initiate the call again or check whether the cluster status is normal. |
| 0183 | 400 | The job is running. | Perform the operation after the current operation is complete. |
| 0185 | 400 | The log type does not exist. | Modify the request parameters based on the error message. |
| 0187 | 400 | The log aggregation path is empty. Logs cannot be queried. | Check whether the job log path is correct. |
| 0188 | 400 | The job query result is empty. Logs cannot be obtained. | Check whether the job log path is correct. |
| 0189 | 400 | Failed to delete the job list. | Initiate the call again or check whether the cluster status is normal. |
| 0190 | 400 | The user who submits the job cannot be empty. | Modify the request parameters based on the error message. |
| 0191 | 400 | Failed to query the user who submits the job on MRS Manager. | Modify the request parameters based on the error message. |
| 0192 | 400 | The current user does not exist on MRS Manager. Grant the user sufficient permissions on IAM and then perform IAM user synchronization on the Dashboard tab page. | Rectify the fault based on the error message. |
| 0193 | 400 | Failed to operate the database job records. | Try to call the API again. |
| 0194 | 400 | Failed to start the launcher and submit the job. | Try to call the API again. |
| 0199 | 400 | Failed to delete the jobs. | Try to call the API again. |
| 0200 | 400 | Failed to kill the jobs on Yarn. | Try to call the API again. |
| 0201 | 400 | The job does not exist. | Modify the request parameters based on the error message. |
| 0202 | 400 | Too many jobs are being submitted, please try again later. | Try to call the API again. |
| 0211 | 400 | The maximum number of bound security groups has been reached. A maximum of four security groups can be bound, excluding the default security group that is automatically created. | Modify the request parameters based on the error message. |
| 12000004 | 500 | Internal server error. | Try to call the API again. |
| 12000020 | 400 | Failed to terminate the cluster. | Try to call the API again. |
| 120000213 | 400 | The region [xxx] does not exist. | Modify the request parameters based on the error message. |
| 120000214 | 400 | No permission to access the AZs [xxx]. The following AZs [xxx] can be accessed. | Modify the request parameters based on the error message. |
| 12000055 | 400 | Failed to open the file. | Try to call the API again. |
| 12000060 | 400 | The number of running jobs per cluster cannot exceed xxx. | Modify the request parameters based on the error message. |
| 12000068 | 400 | If the job type is Hive or Spark Script, the value of the mains should not be left blank. | Modify the request parameters based on the error message. |
| 12000069 | 400 | If the job type is MapReduce or Spark, the value of the libs should not be left blank. | Modify the request parameters based on the error message. |
| 12000070 | 400 | An error occurred while accessing Knox. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000071 | 400 | The Executor server has an internal error. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000073 | 400 | Failed to access the HDFS directory. | Call the API again, contact technical support, or check whether the HDFS service of the cluster is normal. |
| 12000102 | 400 | Failed to stop the cluster. | Initiate the call again or check whether the cluster status is normal. |
| 12000103 | 400 | Failed to start the cluster. | Check whether the MRS cluster status, Master node status, cluster network communication, and security group rules are normal. |
| 12000154 | 400 | IAM synchronization is in progress and cannot be triggered again in the same cluster. Cluster ID: xxx | Perform the operation after the current operation is complete. |
| 12000156 | 400 | Failed to query Iam group | Try to call the API again. |
| 12000157 | 400 | Failed to query Iam user or role | Try to call the API again. |
| 12000163 | 400 | Failed to query Manager user. | Initiate the call again or check whether the cluster status is normal. |
| 12000164 | 400 | Failed to query Manager user group. | Initiate the call again or check whether the cluster status is normal. |
| 130000002 | 400 | The token is invalid. | Update the token or check whether the token is correct. |
| MRS.0010 | 400 | Invalid connector name. The name can contain only uppercase and lowercase letters, digits, hyphens (-), and underscores(_).
The connector ID cannot be left blank.
Unsupported data type: xxx
Unsupported component data type: xxx.
The data connection instance corresponding to connector ID xxx is not found.
The map whose ID is xxx between cluster and data connector is not found.
The mapping between the cluster and data connection corresponding to the connector ID xxx is not found.
The instance ID of RDS cannot be left blank.
Parameters RDS Instance, Database, Username, and Password cannot be left blank.
The AccessKey, SecretKey, and directory of OBS cannot be left blank.
The IP address, port, database, username, and password of JDBC cannot be left blank.
The driver that can be used by xxx is not found.
Data connection type mismatch. The input type is xxx, but the actual data connection type is xxx.
The VPC ID xxx of the RDS instance is inconsistent with the VPC ID xxx of the cluster. 
The subnet ID xxx of the RDS instance is inconsistent with the subnet ID xxx of the cluster.
The security group ID xxx of the RDS instance is inconsistent with the security group ID xxx of the cluster.
The cluster connector mapping already be exists, xxx!
The data connector has been used by another cluster (xxx)!
The connector with same name xxx has already be exists!
Cluster cannot connect this rds database, please check the network/db/user/password!
The RDS instance whose ID is xxx is not found.
The status (xxx) of RDS instance xxx is abnormal.
Failed to sync data connector configuration to cluster. | Locate and rectify the fault based on the error message. |
| MRS.0011 | 400 | SQL typed xxx can not run on the cluster which not installed dependent components.
Cannot execute SQL on a cluster in the xxx state.
Not support sql execution in cluster version xxx.
Request with multiple SQL is not support.
Failed to submit the SQL request to Executor (cluster ID: xxx). | Modify the request parameters based on the error message. |
| MRS.0205 | 400 | Failed to sync agency mapping configuration to cluster. | Check whether the agency is correct. |
| MRS.0206 | 400 | Updating agency mapping task is running. | Perform the operation after the current operation is complete. |
| MRS.0207 | 400 | Parse Json format failed. | Check whether the JSON file is correct. |
| MRS.0208 | 400 | Create or modify policy failed. | Check whether the policy is correct. |
| MRS.0209 | 400 | Assign policy to agency failed. | Check whether the agency is correct. |
| MRS.0210 | 400 | No secu_admin policy. | Obtain related permissions based on the error message. |
| MRS.0211 | 400 | Failed to obtain new agency or new agency does not exist. | Check whether the agency is correct. |
| MRS.0212 | 400 | Updating ECS agency task is running. | Try to call the API again. |
| MRS.0216 | 400 | Failed to update ECS metadata. | Try to call the API again. |
| MRS.0217 | 400 | Failed to unbind policy. | Check whether the policy is correct. |
| MRS.0218 | 400 | Failed to check whether policies are exist or not. | Check whether the policy is correct. |
| 12003006 | 400 | The cluster is not in the [ running ] state. | Wait until the cluster task is complete and the status changes to Running. |
| MRS.0020 | 400 | The cluster does not support add components. | Check the cluster version or cluster type. |
| 12003004 | 400 | Failed to add services. | Initiate the call again or contact technical support. |
| 12003023 | 400 | The following components [xxx] cannot be added to the security cluster where Kerberos authentication is enabled. | Check the component or cluster type. |
| 12003021 | 400 | Can not add the stateful roles [xxx] to the group whose type is task | Check the node group type or role status. |
| MRS.00005045 | 400 | Role xxx must be deployed on the master node. | Modify the request parameters based on the error message. |
| MRS.00005094 | 400 | Role xxx must be deployed on the non-master node. | Modify the request parameters based on the error message. |
| MRS.00005095 | 400 | Role xxx must be deployed on all nodes. | Modify the request parameters based on the error message. |
| MRS.00005096 | 400 | The role metadata is abnormal. | Initiate the call again or contact technical support. |
| 12003022 | 400 | There are multiple roles [xxx] whose local_disks_anti_affinity is true.In strict anti-affinity mode, a node group can have only one role with local_disks_anti_affinity set to true. | Modify the request parameters based on the error message. |
| 12003001 | 400 | The service xxx was installed. | Modify the request parameters based on the error message. |
| 12003008 | 400 | Occur service xxx that depend on xxx, can not add or delete. | Modify the request parameters based on the error message. |
| 12003002 | 400 | The service xxx is not in version metadata. | Initiate the call again or contact technical support. |
| 12003009 | 400 | Can not add services for nodegroup xxx that doesn't have normal hosts. | Initiate the call again or contact technical support. |
| 12003090 | 400 | The index must be greater than zero and an integer. | Modify the request parameters based on the error message. |
| 12003005 | 400 | The role xxx is not belong to the service xxx. | Modify the request parameters based on the error message. |
| 12003012 | 400 | xxx can not deploy to abnormal host, please check. | Modify the request parameters based on the error message. |
| 12003013 | 400 | Can not deploy xxx to xxx, the host state is not normal. | Modify the request parameters based on the error message. |
| MRS.00005097 | 400 | The number of xxx role instances must be greater than or equal to 0 and less than or equal to xxx. | Modify the request parameters based on the error message. |
| 12000405 | 400 | The number of nodes where the xxx role is deployed must be greater than or equal to xxx and less than or equal to xxx. The step is xxx. | Modify the request parameters based on the error message. |
| 12000406 | 400 | The number of nodes where the xxx role is deployed must be greater than or equal to xxx and less than or equal to xxx. | Modify the request parameters based on the error message. |
| 12000407 | 400 | The xxx role must be deployed on xxx nodes. | Modify the request parameters based on the error message. |
| MRS.00005058 | 400 | Current cluster version: xxx does not support config clickhouse password. | Modify the request parameters based on the error message. |
| MRS.00005059 | 400 | Security Cluster does not support config clickhouse password. | Modify the request parameters based on the error message. |
| MRS.00005061 | 400 | Clickhouse user password or default user password can not be empty. | Modify the request parameters based on the error message. |
| 12000077 | 400 | The password of [xxx] must meet the following requirements: 1.must be xxx to xxx characters long. 2.at least contain [xxx] types of the following characters: uppercase letters, lowercase letters, digits, and special characters(`~!@#$%%^&*()-_=+|[{}];:',<.>?). 3.cannot be the username or the username spelled backwards. | Modify the request parameters based on the error message. |
| MRS.00005060 | 400 | Current Service: xxx does not support config password. | Modify the request parameters based on the error message. |
| 12003054 | 400 | The xxx role is missing. Check the request parameters. | Modify the request parameters based on the error message. |

