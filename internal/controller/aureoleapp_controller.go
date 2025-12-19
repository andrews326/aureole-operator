/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/pointer"

	//"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	aureolev1 "github.com/andrews326/aureole-operator/api/v1"
	//apierrors "k8s.io/apimachinery/pkg/api/errors"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"

	appsv1 "k8s.io/api/apps/v1"

	corev1 "k8s.io/api/core/v1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// AureoleAppReconciler reconciles a AureoleApp object
type AureoleAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=aureole.aureole.com,resources=aureoleapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=aureole.aureole.com,resources=aureoleapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=aureole.aureole.com,resources=aureoleapps/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the AureoleApp object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.20.4/pkg/reconcile
func (r *AureoleAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// 1️⃣ Fetch AureoleApp
	var app aureolev1.AureoleApp
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("Reconciling AureoleApp", "name", app.Name)

	// 2️⃣ Define frontend name
	frontendName := app.Name + "-frontend"

	// 3️⃣ Declare empty Deployment object
	var frontend appsv1.Deployment

	// 4️⃣ Try to fetch Deployment
	err := r.Get(ctx, types.NamespacedName{
		Name:      frontendName,
		Namespace: app.Namespace,
	}, &frontend)

	// 5️⃣ Create ONLY if not found
	if err != nil && apierrors.IsNotFound(err) {
		log.Info("Creating Frontend Deployment", "name", frontendName)

		frontend = appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      frontendName,
				Namespace: app.Namespace,
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: &app.Spec.FrontendReplicas,
				Selector: &metav1.LabelSelector{
					MatchLabels: map[string]string{"app": frontendName},
				},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{"app": frontendName},
					},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name:  "frontend",
								Image: "andrews326/aureole-frontend:v1",
								Ports: []corev1.ContainerPort{
									{ContainerPort: 80},
								},
							},
						},
					},
				},
			},
		}

		// Set owner reference
		if err := ctrl.SetControllerReference(&app, &frontend, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		// Create Deployment
		if err := r.Create(ctx, &frontend); err != nil {
			return ctrl.Result{}, err
		}
	}

	// =========================
	// Backend Deployment
	// =========================

	backendName := app.Name + "-backend"
	var backend appsv1.Deployment

	err = r.Get(ctx, types.NamespacedName{
		Name:      backendName,
		Namespace: app.Namespace,
	}, &backend)

	if err != nil && apierrors.IsNotFound(err) {
		log.Info("Creating Backend Deployment", "name", backendName)
		cpu := parseQuantityOrDefault(app.Spec.BackendCPU, "250m")
		memory := parseQuantityOrDefault(app.Spec.BackendMemory, "512Mi")

		backend = appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      backendName,
				Namespace: app.Namespace,
				Labels: map[string]string{
					"app": backendName,
				},
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: &app.Spec.BackendReplicas,
				Selector: &metav1.LabelSelector{
					MatchLabels: map[string]string{
						"app": backendName,
					},
				},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							"app": backendName,
						},
					},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name:  "backend",
								Image: "andrews326/aureole-backend:v2",
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    cpu,
										corev1.ResourceMemory: memory,
									},
									Limits: corev1.ResourceList{
										corev1.ResourceCPU:    cpu,
										corev1.ResourceMemory: memory,
									},
								},

								ImagePullPolicy: corev1.PullIfNotPresent,

								Ports: []corev1.ContainerPort{
									{
										ContainerPort: 8000,
										Name:          "http",
									},
								},

								Env: []corev1.EnvVar{
									{
										Name:  "DATABASE_URL_SYNC",
										Value: "postgresql+psycopg2://postgres:postgres@aureole-postgres:5432/aureole",
									},
									{
										Name:  "DATABASE_URL_ASYNC",
										Value: "postgresql+asyncpg://postgres:postgres@aureole-postgres:5432/aureole",
									},
									{
										Name:  "SECRET_KEY",
										Value: "HastaLaVista",
									},
									{
										Name:  "ALGORITHM",
										Value: "HS256",
									},
									{
										Name:  "ACCESS_TOKEN_EXPIRE_MINUTES",
										Value: "30",
									},
									{
										Name:  "REFRESH_TOKEN_EXPIRE_MINUTES",
										Value: "60",
									},
								},

								ReadinessProbe: &corev1.Probe{
									InitialDelaySeconds: 10,
									PeriodSeconds:       10,
									ProbeHandler: corev1.ProbeHandler{
										HTTPGet: &corev1.HTTPGetAction{
											Path: "/health",
											Port: intstr.FromInt(8000),
										},
									},
								},

								LivenessProbe: &corev1.Probe{
									InitialDelaySeconds: 30,
									PeriodSeconds:       20,
									ProbeHandler: corev1.ProbeHandler{
										HTTPGet: &corev1.HTTPGetAction{
											Path: "/health",
											Port: intstr.FromInt(8000),
										},
									},
								},
							},
						},
					},
				},
			},
		}

		// ⭐ VERY IMPORTANT: Owner Reference
		if err := ctrl.SetControllerReference(&app, &backend, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Create(ctx, &backend); err != nil {
			return ctrl.Result{}, err
		}
	}

	// =========================
	// Postgres StatefulSet
	// =========================

	pgName := app.Name + "-postgres"
	var postgres appsv1.StatefulSet
	storage := parseQuantityOrDefault(app.Spec.PostgresStorage, "10Gi")
	err = r.Get(ctx, types.NamespacedName{
		Name:      pgName,
		Namespace: app.Namespace,
	}, &postgres)

	if err != nil && apierrors.IsNotFound(err) {
		log.Info("Creating Postgres StatefulSet", "name", pgName)

		postgres = appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pgName,
				Namespace: app.Namespace,
			},
			Spec: appsv1.StatefulSetSpec{
				ServiceName: pgName,
				Replicas:    pointer.Int32(1),
				Selector: &metav1.LabelSelector{
					MatchLabels: map[string]string{"app": pgName},
				},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{"app": pgName},
					},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name:  "postgres",
								Image: "ankane/pgvector",
								Ports: []corev1.ContainerPort{
									{ContainerPort: 5432},
								},
								Env: []corev1.EnvVar{
									{Name: "POSTGRES_USER", Value: "postgres"},
									{Name: "POSTGRES_PASSWORD", Value: "postgres"},
									{Name: "POSTGRES_DB", Value: "aureole"}, // ⭐ FIX
									{Name: "PGDATA", Value: "/var/lib/postgresql/data/pgdata"},
								},

								SecurityContext: &corev1.SecurityContext{
									RunAsUser:  ptr.To[int64](999),
									RunAsGroup: ptr.To(int64(999)),
								},
								VolumeMounts: []corev1.VolumeMount{
									{
										Name:      "postgres-data",
										MountPath: "/var/lib/postgresql/data",
									},
								},
							},
						},
					},
				},

				VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name: "postgres-data",
						},
						Spec: corev1.PersistentVolumeClaimSpec{
							AccessModes: []corev1.PersistentVolumeAccessMode{
								corev1.ReadWriteOnce,
							},
							Resources: corev1.VolumeResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceStorage: storage,
								},
							},
						},
					},
				},
			},
		}

		if err := ctrl.SetControllerReference(&app, &postgres, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Create(ctx, &postgres); err != nil {
			return ctrl.Result{}, err
		}
	}

	// SERVICE CREATION FOR FRONTEND BACKEND POSTGRES CAN BE ADDED HERE

	// =========================
	// Frontend Service
	// =========================

	frontendSvcName := app.Name + "-frontend"
	var frontendSvc corev1.Service

	err = r.Get(ctx, types.NamespacedName{
		Name:      frontendSvcName,
		Namespace: app.Namespace,
	}, &frontendSvc)

	if err != nil && apierrors.IsNotFound(err) {
		frontendSvc = corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      frontendSvcName,
				Namespace: app.Namespace,
			},
			Spec: corev1.ServiceSpec{
				Selector: map[string]string{"app": frontendSvcName},
				Ports: []corev1.ServicePort{
					{
						Port:       80,
						TargetPort: intstr.FromInt(80),
					},
				},
				Type: corev1.ServiceTypeNodePort, // access from browser
			},
		}

		ctrl.SetControllerReference(&app, &frontendSvc, r.Scheme)
		r.Create(ctx, &frontendSvc)
	}

	// =========================
	// Backend Service
	// =========================

	backendSvcName := app.Name + "-backend"
	var backendSvc corev1.Service

	err = r.Get(ctx, types.NamespacedName{
		Name:      backendSvcName,
		Namespace: app.Namespace,
	}, &backendSvc)

	if err != nil && apierrors.IsNotFound(err) {
		backendSvc = corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      backendSvcName,
				Namespace: app.Namespace,
			},
			Spec: corev1.ServiceSpec{
				Selector: map[string]string{"app": backendSvcName},
				Ports: []corev1.ServicePort{
					{
						Port:       8000,
						TargetPort: intstr.FromInt(8000),
					},
				},
				Type: corev1.ServiceTypeClusterIP,
			},
		}

		ctrl.SetControllerReference(&app, &backendSvc, r.Scheme)
		r.Create(ctx, &backendSvc)
	}

	// =========================
	// Postgres Service
	// =========================

	pgSvcName := app.Name + "-postgres"
	var pgSvc corev1.Service

	err = r.Get(ctx, types.NamespacedName{
		Name:      pgSvcName,
		Namespace: app.Namespace,
	}, &pgSvc)

	if err != nil && apierrors.IsNotFound(err) {
		pgSvc = corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pgSvcName,
				Namespace: app.Namespace,
			},
			Spec: corev1.ServiceSpec{
				ClusterIP: "None", // headless
				Selector:  map[string]string{"app": pgSvcName},
				Ports: []corev1.ServicePort{
					{
						Port:       5432,
						TargetPort: intstr.FromInt(5432),
					},
				},
			},
		}

		ctrl.SetControllerReference(&app, &pgSvc, r.Scheme)
		r.Create(ctx, &pgSvc)
	}

	return ctrl.Result{}, nil
}

func parseQuantityOrDefault(val string, def string) resource.Quantity {
	if val == "" {
		return resource.MustParse(def)
	}
	return resource.MustParse(val)
}

// SetupWithManager sets up the controller with the Manager.
func (r *AureoleAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&aureolev1.AureoleApp{}).
		Named("aureoleapp").
		Complete(r)
}
