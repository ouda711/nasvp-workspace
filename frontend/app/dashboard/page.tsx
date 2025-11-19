"use client";

import { useState, useEffect } from "react";
import Link from "next/link";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

interface Property {
  id: string;
  building_name: string;
  unit_number: string;
  address: string;
  city: string;
  safety_score: number;
  registration_status: string;
}

interface Alert {
  id: string;
  property_id: string;
  alert_type: string;
  severity: string;
  status: string;
  created_at: string;
}

export default function Dashboard() {
  const [properties, setProperties] = useState<Property[]>([]);
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    try {
      const [propertiesRes, alertsRes] = await Promise.all([
        fetch(`${API_BASE_URL}/properties`),
        fetch(`${API_BASE_URL}/emergency/alerts?limit=10`),
      ]);

      if (propertiesRes.ok) {
        const propertiesData = await propertiesRes.json();
        setProperties(propertiesData);
      }

      if (alertsRes.ok) {
        const alertsData = await alertsRes.json();
        setAlerts(alertsData);
      }
    } catch (error) {
      console.error("Failed to fetch data:", error);
    } finally {
      setLoading(false);
    }
  };

  const getSafetyScoreColor = (score: number) => {
    if (score >= 4) return "text-green-600";
    if (score >= 3) return "text-yellow-600";
    return "text-red-600";
  };

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case "critical":
        return "bg-red-100 text-red-800";
      case "high":
        return "bg-orange-100 text-orange-800";
      case "medium":
        return "bg-yellow-100 text-yellow-800";
      default:
        return "bg-blue-100 text-blue-800";
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center">
        <div className="text-xl text-gray-600">Loading...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <nav className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <Link href="/" className="text-2xl font-bold text-indigo-600">
                NASVP
              </Link>
            </div>
            <div className="flex items-center space-x-4">
              <Link href="/" className="text-gray-700 hover:text-indigo-600">
                Home
              </Link>
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-8">Dashboard</h1>

        <div className="grid md:grid-cols-2 gap-6 mb-8">
          <div className="bg-white rounded-lg shadow-md p-6">
            <h2 className="text-xl font-semibold mb-4">Properties Overview</h2>
            <div className="text-3xl font-bold text-indigo-600">{properties.length}</div>
            <p className="text-gray-600 mt-2">Total registered properties</p>
          </div>

          <div className="bg-white rounded-lg shadow-md p-6">
            <h2 className="text-xl font-semibold mb-4">Active Alerts</h2>
            <div className="text-3xl font-bold text-red-600">
              {alerts.filter((a) => a.status === "active").length}
            </div>
            <p className="text-gray-600 mt-2">Emergency alerts requiring attention</p>
          </div>
        </div>

        <div className="grid md:grid-cols-2 gap-6">
          <div className="bg-white rounded-lg shadow-md p-6">
            <h2 className="text-xl font-semibold mb-4">Properties</h2>
            <div className="space-y-4">
              {properties.length === 0 ? (
                <p className="text-gray-500">No properties registered yet</p>
              ) : (
                properties.map((property) => (
                  <div
                    key={property.id}
                    className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
                  >
                    <div className="flex justify-between items-start mb-2">
                      <div>
                        <h3 className="font-semibold text-gray-900">
                          {property.building_name} - Unit {property.unit_number}
                        </h3>
                        <p className="text-sm text-gray-600">{property.address}, {property.city}</p>
                      </div>
                      <span
                        className={`text-lg font-bold ${getSafetyScoreColor(property.safety_score)}`}
                      >
                        {property.safety_score.toFixed(1)}/5.0
                      </span>
                    </div>
                    <div className="flex items-center justify-between mt-2">
                      <span
                        className={`px-2 py-1 rounded text-xs ${
                          property.registration_status === "approved"
                            ? "bg-green-100 text-green-800"
                            : property.registration_status === "pending"
                            ? "bg-yellow-100 text-yellow-800"
                            : "bg-red-100 text-red-800"
                        }`}
                      >
                        {property.registration_status}
                      </span>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>

          <div className="bg-white rounded-lg shadow-md p-6">
            <h2 className="text-xl font-semibold mb-4">Recent Emergency Alerts</h2>
            <div className="space-y-4">
              {alerts.length === 0 ? (
                <p className="text-gray-500">No alerts</p>
              ) : (
                alerts.map((alert) => (
                  <div
                    key={alert.id}
                    className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
                  >
                    <div className="flex justify-between items-start mb-2">
                      <div>
                        <h3 className="font-semibold text-gray-900 capitalize">
                          {alert.alert_type.replace("_", " ")}
                        </h3>
                        <p className="text-sm text-gray-600">
                          {new Date(alert.created_at).toLocaleString()}
                        </p>
                      </div>
                      <span
                        className={`px-2 py-1 rounded text-xs ${getSeverityColor(alert.severity)}`}
                      >
                        {alert.severity}
                      </span>
                    </div>
                    <div className="mt-2">
                      <span
                        className={`px-2 py-1 rounded text-xs ${
                          alert.status === "active"
                            ? "bg-red-100 text-red-800"
                            : alert.status === "resolved"
                            ? "bg-green-100 text-green-800"
                            : "bg-gray-100 text-gray-800"
                        }`}
                      >
                        {alert.status}
                      </span>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}

