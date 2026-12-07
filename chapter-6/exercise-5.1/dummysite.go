package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

// The GKE controller image sets this at build time.
var siteImage = "dummysite:demo"

var dummySiteKind = schema.GroupVersionKind{
	Group: "stable.dwk", Version: "v1", Kind: "DummySite",
}

// An unstructured object lets us use the existing CRD without generating Go API types.
func newDummySite() *unstructured.Unstructured {
	site := &unstructured.Unstructured{}
	site.SetGroupVersionKind(dummySiteKind)
	return site
}

type dummySiteReconciler struct {
	client.Client
}

func (r *dummySiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	site := newDummySite()
	if err := r.Get(ctx, req.NamespacedName, site); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if site.GetDeletionTimestamp() != nil {
		return ctrl.Result{}, nil
	}

	websiteURL, _, err := unstructured.NestedString(site.Object, "spec", "website_url")
	if err != nil {
		return ctrl.Result{}, err
	}
	if websiteURL == "" {
		ctrl.LoggerFrom(ctx).Info("Waiting for spec.website_url")
		return ctrl.Result{}, nil
	}

	key := client.ObjectKey{Namespace: req.Namespace, Name: "dummysite-" + req.Name}
	deployment := &appsv1.Deployment{}
	err = r.Get(ctx, key, deployment)
	if err == nil {
		return ctrl.Result{}, nil
	}
	if !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	var replicas int32 = 1
	labels := map[string]string{"dummysite-uid": string(site.GetUID())}
	owner := metav1.NewControllerRef(site, dummySiteKind)
	owner.BlockOwnerDeletion = nil
	deployment = &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:            key.Name,
			Namespace:       key.Namespace,
			OwnerReferences: []metav1.OwnerReference{*owner},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "site",
						Image: siteImage,
						SecurityContext: &corev1.SecurityContext{
							AllowPrivilegeEscalation: new(bool),
						},
						Env: []corev1.EnvVar{{Name: "WEBSITE_URL", Value: websiteURL}},
					}},
				},
			},
		},
	}
	return ctrl.Result{}, r.Create(ctx, deployment)
}

func main() {
	if err := runController(); err != nil {
		log.Fatal(err)
	}
}

func runController() error {
	ctrl.SetLogger(logr.FromSlogHandler(slog.Default().Handler()))
	config, err := ctrl.GetConfig()
	if err != nil {
		return err
	}
	options := ctrl.Options{
		Metrics: server.Options{BindAddress: "0"},
	}
	if namespace := os.Getenv("POD_NAMESPACE"); namespace != "" {
		options.Cache.DefaultNamespaces = map[string]cache.Config{namespace: {}}
	}
	manager, err := ctrl.NewManager(config, options)
	if err != nil {
		return err
	}
	reconciler := &dummySiteReconciler{Client: manager.GetClient()}
	if err := ctrl.NewControllerManagedBy(manager).
		For(newDummySite()).
		Owns(&appsv1.Deployment{}).
		Complete(reconciler); err != nil {
		return err
	}
	return manager.Start(ctrl.SetupSignalHandler())
}
